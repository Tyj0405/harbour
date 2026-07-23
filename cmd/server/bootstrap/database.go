package bootstrap

import (
	"context"

	"github.com/anchoranger/harbour/internal/infrastructure"
	"github.com/anchoranger/harbour/pkg/env"
	"github.com/jackc/pgx/v5"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
)

func GetDatabase(ctx context.Context, logger *otelzap.Logger, conf *env.DatabaseConfig) *pgx.Conn {
	if logger == nil {
		panic("logger is nil")
	}
	if conf == nil {
		panic("database config is nil")
	}
	db := infrastructure.GetPostgresDatabase(ctx, conf)
	return db
}
