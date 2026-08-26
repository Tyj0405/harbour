package bootstrap

import (
	"context"
	"net/http"

	"github.com/anchoranger/harbour/internal/env"
	"github.com/anchoranger/harbour/internal/infrastructure"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

func GetHandler(_ context.Context, logger *otelzap.Logger, pool *pgxpool.Pool, redis *redis.Client, config *env.GlobalConfig) http.Handler {
	if logger == nil {
		panic("logger is nil")
	}
	if pool == nil {
		panic("pool is nil")
	}
	if redis == nil {
		panic("redis is nil")
	}
	if config == nil {
		panic("global config is nil")
	}

	sessionManager := infrastructure.GetSessionManager(redis)

	mux := http.NewServeMux()
	infrastructure.RegisterHandlers(mux, pool, sessionManager)

	// TODO: add otel middleware to handler
	return sessionManager.LoadAndSave(mux)
}
