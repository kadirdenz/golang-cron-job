package infrastructure

import "go.uber.org/zap"

type zapLogger struct {
	logger *zap.Logger
}

type Logger interface {
	Info(message string, args ...interface{})
	Error(message string, args ...interface{})
	Warn(message string, args ...interface{})
	Debug(message string, args ...interface{})
	Fatal(message string, args ...interface{})
	Panic(message string, args ...interface{})
}

func NewLogger() Logger {
	return zapLogger{
		logger: zap.NewExample(),
	}
}

func (z zapLogger) Info(message string, args ...interface{}) {
	z.logger.Info(message, zap.Any("args", args))
}

func (z zapLogger) Error(message string, args ...interface{}) {
	z.logger.Error(message, zap.Any("args", args))
}

func (z zapLogger) Warn(message string, args ...interface{}) {
	z.logger.Warn(message, zap.Any("args", args))
}

func (z zapLogger) Debug(message string, args ...interface{}) {
	z.logger.Debug(message, zap.Any("args", args))
}

func (z zapLogger) Fatal(message string, args ...interface{}) {
	z.logger.Fatal(message, zap.Any("args", args))
}

func (z zapLogger) Panic(message string, args ...interface{}) {
	z.logger.Panic(message, zap.Any("args", args))
}
