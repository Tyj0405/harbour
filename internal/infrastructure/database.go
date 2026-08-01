package infrastructure

import (
	"context"
	"fmt"

	"github.com/anchoranger/harbour/pkg/env"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	pgxgeos "github.com/twpayne/pgx-geos"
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

	config := pool.Config()
	config.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		err := pgxgeos.Register(ctx, conn, geos.NewContext())
		if err != nil {
			return err
		}
		return nil
	}

	return pool
}
