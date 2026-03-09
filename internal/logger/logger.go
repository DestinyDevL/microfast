package logger

import (
	"sync"

	"go.uber.org/zap"
)

var (
	zapLogger *zap.Logger
	once      sync.Once
)

// InitLogger initialises the global production logger.
// Safe for concurrent use; the logger is created exactly once.
func InitLogger() {
	once.Do(func() {
		l, err := zap.NewProduction()
		if err != nil {
			panic(err)
		}
		zapLogger = l
	})
}

// L returns the global logger instance.
func L() *zap.Logger {
	InitLogger()
	return zapLogger
}
