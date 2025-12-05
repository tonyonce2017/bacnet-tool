package main

import (
	"github.com/spf13/viper"
	"time"
)

// Config 应用配置
type Config struct {
	General  GeneralConfig  `mapstructure:"general"`
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	JWT      JWTConfig      `mapstructure:"jwt"`
	Logger   LoggerConfig   `mapstructure:"logger"`
	Cache    Cache          `mapstructure:"cache"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Port int `mapstructure:"port"`
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Type            string        `mapstructure:"type"`
	DSN             string        `mapstructure:"dsn"`
	MaxIdleConns    int           `mapstructure:"max_idle_conns"`
	MaxOpenConns    int           `mapstructure:"max_open_conns"`
	ConnMaxLifetime time.Duration `mapstructure:"conn_max_lifetime"`
}

// JWTConfig JWT配置
type JWTConfig struct {
	Secret string        `mapstructure:"secret"`
	Expire time.Duration `mapstructure:"expire"`
}

// LoggerConfig 日志配置
type LoggerConfig struct {
	Level        string `mapstructure:"level"`
	Path         string `mapstructure:"path"`
	MaxSize      int    `mapstructure:"max_size"`
	MaxBackup    int    `mapstructure:"max_backup"`
	MaxAge       int    `mapstructure:"max_age"`
	Compress     bool   `mapstructure:"compress"`
	Format       string `mapstructure:"format"`
	PushURL      string `mapstructure:"push_url"`
	PushInterval int    `mapstructure:"push_interval"`
}

// Cache 缓存配置
type Cache struct {
	Type     int    `mapstructure:"type"`
	Addr     string `mapstructure:"addr"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

// GeneralConfig 通用配置
type GeneralConfig struct {
	IoReaderTimeout int `mapstructure:"io-reader-timeout"`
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
