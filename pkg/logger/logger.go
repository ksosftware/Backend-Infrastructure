package logger

import (
	"os"
	"sync"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	log  *zap.SugaredLogger
	once sync.Once
)

func Init(env string) {
	once.Do(func() {
		var config zap.Config

		if env == "production" {
			config = zap.NewProductionConfig()
			config.EncoderConfig.TimeKey = "timestamp"
			config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
		} else {
			config = zap.NewDevelopmentConfig()
			config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
		}

		config.OutputPaths = []string{"stdout"}
		config.ErrorOutputPaths = []string{"stderr"}

		logger, err := config.Build(zap.AddCallerSkip(1))
		if err != nil {
			panic(err)
		}

		log = logger.Sugar()
	})
}

func Get() *zap.SugaredLogger {
	if log == nil {
		Init(os.Getenv("APP_ENV"))
	}
	return log
}

func Info(msg string, keysAndValues ...interface{})  { Get().Infow(msg, keysAndValues...) }
func Error(msg string, keysAndValues ...interface{}) { Get().Errorw(msg, keysAndValues...) }
func Debug(msg string, keysAndValues ...interface{}) { Get().Debugw(msg, keysAndValues...) }
func Warn(msg string, keysAndValues ...interface{})  { Get().Warnw(msg, keysAndValues...) }
func Fatal(msg string, keysAndValues ...interface{}) { Get().Fatalw(msg, keysAndValues...) }

func Sync() {
	if log != nil {
		_ = log.Sync()
	}
}
