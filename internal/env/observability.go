package env

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

type LogLevel string

const (
	LogLevelDevelopment LogLevel = "development"
	LogLevelProduction  LogLevel = "production"
)

type ObservabilityTracerDsn struct {
	Jaeger    string `envconfig:"JAEGER" default:""`
	Sentry    string `envconfig:"SENTRY" default:""`
	Uptrace   string `envconfig:"UPTRACE" default:""`
	Collector string `envconfig:"COLLECTOR" default:""`
}

type ObservabilityMeterDsn struct {
	Uptrace   string `envconfig:"UPTRACE" default:""`
	Collector string `envconfig:"COLLECTOR" default:""`
}

type ObservabilityConfig struct {
	Enabled   bool                   `envconfig:"ENABLED" default:"true"`
	LogLevel  LogLevel               `envconfig:"LOG_LEVEL" default:"production"`
	LogStdout bool                   `envconfig:"LOG_STDOUT" default:"false"`
	TracerDsn ObservabilityTracerDsn `ignored:"true"`
	MeterDsn  ObservabilityMeterDsn  `ignored:"true"`
}

func LoadObservabilityConfig() ObservabilityConfig {
	var tracerDsns ObservabilityTracerDsn
	if err := envconfig.Process("OTEL_TRACER_DSN", &tracerDsns); err != nil {
		panic(fmt.Sprintf("Failed to load observability tracer dsn config: %v", err))
	}
	var meterDsns ObservabilityMeterDsn
	if err := envconfig.Process("OTEL_METER_DSN", &meterDsns); err != nil {
		panic(fmt.Sprintf("Failed to load observability meter dsn config: %v", err))
	}
	var conf ObservabilityConfig
	if err := envconfig.Process("OTEL", &conf); err != nil {
		panic(fmt.Sprintf("Failed to load observability config: %v", err))
	}
	conf.TracerDsn = tracerDsns
	conf.MeterDsn = meterDsns
	return conf
}
