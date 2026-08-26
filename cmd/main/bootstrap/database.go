package bootstrap

import (
	"context"

	"github.com/anchoranger/harbour/internal/env"
	"github.com/anchoranger/harbour/internal/infrastructure"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

func GetDatabase(ctx context.Context, logger *otelzap.Logger, conf *env.DatabaseConfig) *pgxpool.Pool {
	if logger == nil {
		panic("logger is nil")
	}
	if conf == nil {
		panic("database config is nil")
	}
	pool := infrastructure.GetPostgresDatabase(ctx, conf)
	return pool
}
