package main

import (
	"github.com/natefinch/lumberjack"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"loki-iot/internal/pkg/config"
	"os"
	"time"
)

// InitLogger 初始化日志
func InitLogger(cfg *config.LoggerConfig) (*zap.Logger, error) {
	// 1. 配置日志文件轮换
	lumberjackLogger := &lumberjack.Logger{
		Filename:   cfg.Path,
		MaxSize:    cfg.MaxSize, // MB
		MaxBackups: cfg.MaxBackup,
		MaxAge:     cfg.MaxAge, // 天
		Compress:   cfg.Compress,
		LocalTime:  true,
	}

	// 2. 配置 Zap 的编码器 (Encoder)
	encoderCfg := zap.NewProductionEncoderConfig()
	encoderCfg.EncodeTime = func(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
		enc.AppendString(t.Format("2006-01-02 15:04:05"))
	} // 时间格式：2006-01-02 15:04:05
	encoderCfg.TimeKey = "time"
	encoderCfg.EncodeLevel = zapcore.CapitalLevelEncoder // 控制台带颜色，文件不带颜色 (zapcore.CapitalLevelEncoder)
	encoderCfg.EncodeCaller = zapcore.ShortCallerEncoder // 短文件名:行号

	// 文件输出不带颜色
	fileEncoder := zapcore.NewJSONEncoder(encoderCfg) // 文件通常用 JSON 格式

	// 控制台输出带颜色
	encoderCfg.EncodeLevel = zapcore.CapitalColorLevelEncoder
	consoleEncoder := zapcore.NewConsoleEncoder(encoderCfg)

	// 3. 设置日志等级
	// 从环境变量或配置中读取日志等级，例如 "DEBUG", "INFO", "WARN", "ERROR", "FATAL"
	logLevel, err := zap.ParseAtomicLevel(cfg.Level)
	if err != nil {
		return nil, err
	}

	// 4. 配置核心 (Core)
	// 将文件输出和控制台输出连接起来，并设置各自的等级
	core := zapcore.NewTee( // Tee 允许多个写入器
		zapcore.NewCore(fileEncoder, zapcore.AddSync(lumberjackLogger), logLevel), // 文件输出：JSON 格式，所有等级
		zapcore.NewCore(consoleEncoder, zapcore.AddSync(os.Stdout), logLevel),     // 控制台输出：文本格式，所有等级
	)

	// 5. 构建 Zap lg
	logger := zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel)) // 添加调用者信息，Error 及以上记录堆栈

	return logger, nil
}
