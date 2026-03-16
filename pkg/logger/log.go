package logger

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func New() *zap.Logger {
	level := zapcore.DebugLevel
	if os.Getenv("APP_ENV") == "production" {
		level = zapcore.InfoLevel
	}

	config := zap.NewProductionConfig()
	config.Level = zap.NewAtomicLevelAt(level)
	if os.Getenv("APP_ENV") == "development" {
		config = zap.NewDevelopmentConfig()
	}

	log, _ := config.Build(
		zap.AddCaller(),
		zap.AddStacktrace(zapcore.ErrorLevel),
	)
	return log
}
