package main

import (
	"encoding/json"
	"log"
	"os"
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
	file, err := os.ReadFile("ba.json")
	if err != nil {
		log.Panicf("无法读取BA配置：%s", err)
	}

	var ba = &DomainBA{}

	err = json.Unmarshal(file, ba)
	if err != nil {
		log.Panicf("无法解析BA配置：%s", err)
	}
	//BA客户端初始化

	//循环读取BA数据
	//推送BA读取结果
	//接受BA写入指令

}
