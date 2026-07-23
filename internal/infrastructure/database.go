package infrastructure

import (
	"context"
	"fmt"

	"github.com/anchoranger/harbour/pkg/env"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/twpayne/go-geos"
	pgxgeos "github.com/twpayne/pgx-geos"
)

func GetPostgresDatabase(ctx context.Context, dbConfig *env.DatabaseConfig) *pgx.Conn {
	dsn := fmt.Sprintf(
		"user=%s password=%s dbname=%s host=%s port=%d sslmode=disable",
		dbConfig.User, dbConfig.Password, dbConfig.Name, dbConfig.Host, dbConfig.Port,
	)
	db, err := pgx.Connect(ctx, dsn)
	if err != nil {
		panic(err)
	}

	config := db.Config()
	config.AfterConnect = func(ctx context.Context, _ *pgconn.PgConn) error {
		err := pgxgeos.Register(ctx, db, geos.NewContext())
		if err != nil {
			return err
		}
		return nil
	}

	return db
}
