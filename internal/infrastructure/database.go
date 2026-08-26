package infrastructure

import (
	"context"
	"fmt"

	"github.com/anchoranger/harbour/internal/env"
	"github.com/jackc/pgx/v5/pgxpool"
)

func GetPostgresDatabase(ctx context.Context, dbConfig *env.DatabaseConfig) *pgxpool.Pool {
	dsn := fmt.Sprintf(
		"user=%s password=%s dbname=%s host=%s port=%d sslmode=disable",
		dbConfig.User, dbConfig.Password, dbConfig.Name, dbConfig.Host, dbConfig.Port,
	)
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		panic(err)
	}

	return pool
}
