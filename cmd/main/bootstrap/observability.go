package bootstrap

import (
	"context"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/anchoranger/harbour/internal/env"
	"github.com/anchoranger/harbour/internal/infrastructure/observability"
)

type ObservabilityResults struct {
	Logger                *otelzap.Logger
	TracerShutdownHandler func(context.Context) error
	MeterShutdownHandler  func(context.Context) error
}

func GetObservability(_ context.Context, conf env.ObservabilityConfig) ObservabilityResults {
	resp := ObservabilityResults{
		Logger: observability.InitLogger(conf.LogLevel),
	}

	if !conf.Enabled {
		return resp
	}

	// TODO: setup tracer
	// TODO: setup meter

	return resp
}
