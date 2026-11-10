package bootstrap

import (
	"context"
	"net/http"

	"github.com/redis/go-redis/v9"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/anchoranger/harbour/internal/env"
	"github.com/anchoranger/harbour/internal/infrastructure"
	"github.com/anchoranger/harbour/internal/infrastructure/database"
)

func GetHandler(_ context.Context, pool *database.Pool, redis *redis.Client, logger *otelzap.Logger, global env.GlobalConfig) http.Handler {
	if logger == nil {
		panic("logger is nil")
	}
	if pool == nil {
		panic("pool is nil")
	}

	return infrastructure.NewHandler(pool, redis, logger, global)
}
