package log

import (
	"os"
	"sync"
	"sync/atomic"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type ZapSugaredConsoleLoggerExtension struct {
	l         *zap.SugaredLogger
	initFlag  atomic.Bool
	initMutex sync.Mutex
}

func (z *ZapSugaredConsoleLoggerExtension) init() {
	if z.initFlag.Load() {
		return
	}

	z.initMutex.Lock()
	defer func() {
		z.initMutex.Unlock()
		z.initFlag.Store(true)
	}()

	if z.initFlag.Load() {
		return
	}

	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.TimeKey = "timestamp"
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	encoder := zapcore.NewJSONEncoder(encoderConfig)

	core := zapcore.NewTee(
		zapcore.NewCore(
			encoder,
			zapcore.AddSync(os.Stdout),
			zap.LevelEnablerFunc(func(lvl zapcore.Level) bool {
				return lvl <= zap.WarnLevel
			}),
		),
		zapcore.NewCore(
			encoder,
			zapcore.AddSync(os.Stderr),
			zap.LevelEnablerFunc(func(lvl zapcore.Level) bool {
				return lvl >= zap.ErrorLevel
			}),
		),
	)
	
	l := zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1))
	z.l = l.Sugar()
	
}
func (z *ZapSugaredConsoleLoggerExtension) Debug(msg string, param ...any) {
	z.init()
	z.l.Debugf(msg, param)
}

func (z *ZapSugaredConsoleLoggerExtension) Error(msg string, param ...any) {
	z.init()
	z.l.Errorf(msg, param)
}

func (z *ZapSugaredConsoleLoggerExtension) Info(msg string, param ...any) {
	z.init()
	z.l.Infof(msg, param)
}

func (z *ZapSugaredConsoleLoggerExtension) Warn(msg string, param ...any) {
	z.init()
	z.l.Warnf(msg, param)
}

func (z *ZapSugaredConsoleLoggerExtension) Close() error {
	_ = z.l.Sync()
	return nil
}