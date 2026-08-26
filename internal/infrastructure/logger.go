package infrastructure

import (
	"github.com/anchoranger/harbour/internal/env"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func InitLogger(logLevel env.LogLevel) *otelzap.Logger {
	var (
		logger   *zap.Logger
		minLevel zapcore.Level
		err      error
	)

	switch logLevel {
	case env.LogLevelDevelopment:
		minLevel = zap.DebugLevel
		logger, err = zap.NewDevelopment()
	case env.LogLevelProduction:
		minLevel = zap.InfoLevel
		logger, err = zap.NewProduction()
	default:
		panic("Unknown log level")
	}
	if err != nil {
		panic(err)
	}

	wrappedLogger := otelzap.New(logger, otelzap.WithMinLevel(minLevel))
	otelzap.ReplaceGlobals(wrappedLogger)
	return wrappedLogger
}
