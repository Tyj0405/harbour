package bootstrap

import (
	"context"
	"net/http"

	"github.com/anchoranger/harbour/internal/infrastructure"
	"github.com/anchoranger/harbour/internal/infrastructure/database"
	"github.com/redis/go-redis/v9"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

func GetHandler(_ context.Context, logger *otelzap.Logger, pool *database.Pool, redis *redis.Client) http.Handler {
	if logger == nil {
		panic("logger is nil")
	}
	if pool == nil {
		panic("pool is nil")
	}
	if redis == nil {
		panic("redis is nil")
	}

	return infrastructure.NewHandler(pool, logger, redis)
}
