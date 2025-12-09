package main

import (
	"github.com/spf13/viper"
)

// Config 应用配置
type Config struct {
	Logger  LoggerConfig `mapstructure:"logger"`
	Bacnet  Bacnet       `mapstructure:"bacnet"`
	Mqtt    Mqtt         `mapstructure:"mqtt"`
	General General      `mapstructure:"general"`
}

type General struct {
	TenantId string `mapstructure:"tenant_id"`
}

// Bacnet 服务器配置
type Bacnet struct {
	LocalPort     int `mapstructure:"local_port"`
	FetchInterval int `mapstructure:"fetch_interval"`
}

// Mqtt mqtt配置
type Mqtt struct {
	Addr     string `mapstructure:"addr"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
}

// LoggerConfig 日志配置
type LoggerConfig struct {
	Level     string `mapstructure:"level"`
	Path      string `mapstructure:"path"`
	MaxSize   int    `mapstructure:"max_size"`
	MaxBackup int    `mapstructure:"max_backup"`
	MaxAge    int    `mapstructure:"max_age"`
	Compress  bool   `mapstructure:"compress"`
}

// InitConfig 初始化配置
func InitConfig(filePath string) (*Config, error) {
	viper.SetConfigFile(filePath)
	viper.SetConfigType("toml")

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	var cfg = &Config{}

	if err := viper.Unmarshal(cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}
