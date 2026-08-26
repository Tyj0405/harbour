package bootstrap

import (
	"context"

	"github.com/anchoranger/harbour/internal/env"
	"github.com/anchoranger/harbour/internal/infrastructure"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

type ObservabilityResults struct {
	Logger                *otelzap.Logger
	TracerShutdownHandler func(context.Context) error
	MeterShutdownHandler  func(context.Context) error
}

func GetObservability(_ context.Context, conf *env.ObservabilityConfig) ObservabilityResults {
	if conf == nil {
		panic("observability config is nil")
	}

	resp := ObservabilityResults{
		Logger: infrastructure.InitLogger(conf.LogLevel),
	}

	if !conf.Enabled {
		return resp
	}

	// TODO: setup tracer
	// TODO: setup meter

	return resp
}
