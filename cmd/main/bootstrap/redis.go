package bootstrap

import (
	"context"

	"github.com/anchoranger/harbour/internal/env"
	"github.com/anchoranger/harbour/internal/infrastructure"
	"github.com/redis/go-redis/v9"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

func GetRedis(_ context.Context, logger *otelzap.Logger, config *env.RedisConfig) *redis.Client {
	if logger == nil {
		panic("logger is nil")
	}
	if config == nil {
		panic("redis config is nil")
	}

	return infrastructure.GetRedis(config)
}
