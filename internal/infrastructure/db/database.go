package db

import (
	"context"

	"github.com/anchoranger/harbour/internal/env"
	"github.com/jackc/pgx/v5/pgxpool"
)

func GetPostgresDatabase(ctx context.Context, dbConfig *env.DatabaseConfig) *pgxpool.Pool {
	pool, err := pgxpool.New(ctx, dbConfig.AsPostgresDsn())
	if err != nil {
		panic(err)
	}

	return pool
}
