package bootstrap

import (
	"context"

	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	"github.com/anchoranger/harbour/internal/env"
	"github.com/anchoranger/harbour/internal/infrastructure/database"
)

func GetDatabase(ctx context.Context, logger *otelzap.Logger, conf env.DatabaseConfig) *database.Pool {
	if logger == nil {
		panic("logger is nil")
	}

	pool, err := database.New(ctx, conf)
	if err != nil {
		panic("Database cant be opened.")
	}
	return pool
}
