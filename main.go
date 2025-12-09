package main

import (
	"encoding/json"
	"fmt"
	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/ytuox/bacnet"
	"github.com/ytuox/bacnet/btypes"
	"go.uber.org/zap"
	"log"
	"math"
	"os"
	"strconv"
	"time"
)

func main() {
	//初始化配置
	cfg, err := InitConfig("config.toml")
	if err != nil {
		log.Panicf("配置文件读取失败：%s", err)
	}
	//初始化日志
	logger, err := InitLogger(&cfg.Logger)
	if err != nil {
		log.Panicf("日志初始化错误：%s", err)
	}
	//加载BA配置
	file, err := os.ReadFile("bacnet.json")
	if err != nil {
		logger.Panic("无法读取BA配置", zap.Error(err))
	}
	//读取BA点位
	var devices []BacnetDevice
	err = json.Unmarshal(file, &devices)
	if err != nil {
		logger.Panic("无法读取BA设备配置", zap.Error(err))
	}

	//创建BA客户端实例
	bacnetClient, err := bacnet.NewClient(&bacnet.ClientBuilder{
		Ip:   "0.0.0.0",
		Port: cfg.Bacnet.LocalPort,
	})
	if err != nil {
		logger.Panic("无法创建BA客户端实例", zap.Error(err))
	}
	defer bacnetClient.Close()
	go bacnetClient.ClientRun()

	//mqtt配置
	opts := mqtt.NewClientOptions()
	opts.AddBroker(cfg.Mqtt.Addr)
	opts.SetUsername(cfg.Mqtt.Username)
	opts.SetPassword(cfg.Mqtt.Password)
	opts.OnConnect = func(client mqtt.Client) {
		logger.Info("mqtt broker连接成功")
		//订阅主题
		go func() {
			//指令下发
			topic := fmt.Sprintf("bacnet/properties/%s/set", cfg.General.TenantId)
			token := client.Subscribe(topic, 1, func(client mqtt.Client, msg mqtt.Message) {
				logger.Info("mqtt收到消息", zap.String("topic", msg.Topic()), zap.ByteString("payload", msg.Payload()))

				set := Set{}
				err := json.Unmarshal(msg.Payload(), &set)
				if err != nil {
					logger.Warn("非法指令格式", zap.Error(err))
					return
				}

				//定位设备信息
				for _, device := range devices {
					if set.DeviceName == device.DeviceName {
						//定位对象和属性
						for _, obj := range device.Objects {
							for _, property := range obj.Properties {
								if property.PropertyName == set.Property {
									//创建设备实例
									mac := make([]byte, 6)
									_, err = fmt.Sscanf(device.Ip, "%d.%d.%d.%d", &mac[0], &mac[1], &mac[2], &mac[3])
									if err != nil {
										logger.Warn("无法解析目标ip", zap.Error(err))
										continue
									}
									mac[4] = byte(device.Port >> 8)
									mac[5] = byte(device.Port & 0x00FF)
									dv := btypes.Device{
										DeviceID: 100,
										Ip:       device.Ip,
										Port:     device.Port,
										MaxApdu:  1476,
										Addr: btypes.Address{
											MacLen: 6,
											Mac:    mac,
										},
									}

									//创建属性实例
									object := btypes.Object{
										ID: btypes.ObjectID{
											Type:     btypes.GetType(obj.ObjectType),
											Instance: btypes.ObjectInstance(obj.ObjectInstance),
										},
									}
									pt := btypes.Property{
										Type:       btypes.PropertyType(property.PropertyType),
										ArrayIndex: property.ArrayIndex,
										Priority:   btypes.Normal,
										Data:       convertValue(set.Value, property.ValueType),
									}
									object.Properties = []btypes.Property{pt}

									wp := btypes.PropertyData{
										Object: object,
									}

									err := bacnetClient.WriteProperty(dv, wp)
									if err != nil {
										logger.Warn("写入属性失败", zap.String("property", set.Property), zap.Error(err))
										return
									}
									return
								}
							}
						}
					}
				}
			})
			token.Wait()
			if token.Error() != nil {
				logger.Warn("mqtt主题订阅失败", zap.String("topic", topic), zap.Error(token.Error()))
			}
		}()
	}
	opts.OnConnectionLost = func(client mqtt.Client, err error) {
		logger.Info("mqtt已断开连接", zap.Error(err))
	}
	opts.SetAutoReconnect(true)
	opts.SetConnectRetry(true)
	opts.SetConnectRetryInterval(10 * time.Second)
	opts.SetCleanSession(true)
	//创建mqtt客户端实例
	mqttClient := mqtt.NewClient(opts)
	//异步连接，不等待结果
	mqttClient.Connect()

	//循环读取BA设备属性
	ticker := time.NewTicker(time.Duration(cfg.Bacnet.FetchInterval) * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		//mqtt没有连接成功
		if !mqttClient.IsConnected() {
			continue
		}

		for _, device := range devices {
			upload := &Upload{
				DeviceName: device.DeviceName,
			}

			//创建设备实例
			mac := make([]byte, 6)
			_, err = fmt.Sscanf(device.Ip, "%d.%d.%d.%d", &mac[0], &mac[1], &mac[2], &mac[3])
			if err != nil {
				logger.Warn("无法解析目标ip", zap.Error(err))
				continue
			}
			mac[4] = byte(device.Port >> 8)
			mac[5] = byte(device.Port & 0x00FF)
			dv := btypes.Device{
				DeviceID: 100,
				Ip:       device.Ip,
				Port:     device.Port,
				MaxApdu:  1476,
				Addr: btypes.Address{
					MacLen: 6,
					Mac:    mac,
				},
			}
			//遍历请求对象
			for _, object := range device.Objects {
				//创建对象实例
				obj := btypes.Object{
					ID: btypes.ObjectID{
						Type:     btypes.GetType(object.ObjectType),
						Instance: btypes.ObjectInstance(object.ObjectInstance),
					},
				}
				//遍历请求属性
				for _, property := range object.Properties {
					//创建属性实例
					pt := btypes.Property{
						Type:       btypes.PropertyType(property.PropertyType),
						ArrayIndex: property.ArrayIndex,
					}
					obj.Properties = []btypes.Property{pt}

					rp := btypes.PropertyData{
						Object: obj,
					}

					//读取属性
					prop, err := bacnetClient.ReadProperty(dv, rp)
					if err != nil {
						logger.Warn("读取点位错误", zap.Error(err))
						continue
					}

					//解析结果
					if len(prop.Object.Properties) > 0 {
						v := prop.Object.Properties[0].Data
						logger.Info("读取属性结果", zap.String("name", property.PropertyName), zap.Any("value", v))
						upload.Properties = append(upload.Properties, Property{
							Name:  property.PropertyName,
							Value: v,
						})
					}
				}
			}
			//推送BA读取结果
			result, err := json.Marshal(upload)
			if err != nil {
				logger.Warn("无法将属性结果序列化为json", zap.Error(err))
				continue
			}
			topic := fmt.Sprintf("bacnet/properties/%s/upload", cfg.General.TenantId)
			go func() {
				token := mqttClient.Publish(topic, 0, false, result)
				token.Wait()
				if token.Error() != nil {
					logger.Warn("mqtt消息推送失败", zap.String("topic", topic), zap.Error(token.Error()))
				}
			}()
		}
	}
}

func convertValue(value interface{}, valueType string) interface{} {
	switch val := value.(type) {
	case float32:
		switch valueType {
		case "string":
			return fmt.Sprintf("%f", val)
		case "float64":
			if val > math.MaxFloat32 || val < math.SmallestNonzeroFloat32 && val != 0 {
				return val
			}
			return float64(val)
		case "int":
			return int(val)
		case "int32":
			return int32(val)
		case "int64":
			return int64(val)
		case "bool":
			return val != 0
		default:
			return val
		}
	case float64:
		switch valueType {
		case "string":
			return fmt.Sprintf("%f", val)
		case "int":
			return int(val)
		case "float32":
			return float32(val)
		case "int32":
			return int32(val)
		case "int64":
			return int64(val)
		case "bool":
			return val != 0
		default:
			return val
		}
	case int:
		switch valueType {
		case "string":
			return fmt.Sprintf("%d", val)
		case "float32":
			return float32(val)
		case "float64":
			return float64(val)
		case "int32":
			return int32(val)
		case "int64":
			return int64(val)
		case "bool":
			return val != 0
		default:
			return val
		}
	case string:
		switch valueType {
		case "string":
			return fmt.Sprintf("%d", val)
		case "float32":
			if re, err := strconv.ParseFloat(val, 32); err == nil {
				return float32(re)
			}
			return val
		case "float64":
			if re, err := strconv.ParseFloat(val, 64); err == nil {
				return re
			}
			return val
		case "int32":
			if re, err := strconv.ParseInt(val, 10, 32); err == nil {
				return int32(re)
			}
			return val
		case "int64":
			if re, err := strconv.ParseInt(val, 10, 64); err == nil {
				return re
			}
			return val
		case "bool":
			if re, err := strconv.ParseBool(val); err == nil {
				return re
			}
			return val
		default:
			return val
		}
	case bool:
		switch valueType {
		case "string":
			return fmt.Sprintf("%t", val)
		case "float32", "float64", "int32", "int64":
			if val {
				return 1
			} else {
				return 0
			}
		default:
			return val
		}
	default:
		return val
	}
}
