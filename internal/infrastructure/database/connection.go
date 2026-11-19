package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	pgxgeom "github.com/twpayne/pgx-geom"

	"github.com/anchoranger/harbour/internal/env"
	"github.com/anchoranger/harbour/internal/infrastructure/database/migrate"
)

type Pool struct {
	*pgxpool.Pool

	config env.DatabaseConfig
}

func registerCustomTypes(conn *pgx.Conn, types []string) error {
	for _, ty := range types {
		t, err := conn.LoadType(context.Background(), ty)
		if err != nil {
			return err
		}
		conn.TypeMap().RegisterType(t)

		t, err = conn.LoadType(context.Background(), fmt.Sprintf("_%v", ty))
		if err != nil {
			return err
		}
		conn.TypeMap().RegisterType(t)
	}
	return nil
}

func New(ctx context.Context, dbConfig env.DatabaseConfig) (*Pool, error) {
	config, err := pgxpool.ParseConfig(dbConfig.AsPostgresDsn())
	if err != nil {
		return nil, err
	}

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, err
	}

	return &Pool{pool, dbConfig}, nil
}

func (p *Pool) WithSchema[K any](
	ctx context.Context,
	schema string,
	fn func(ctx context.Context, tx pgx.Tx) (K, error),
	afterConnect func(ctx context.Context, conn *pgx.Conn) error,
) (K, error) {
	var ret K

	conn, err := p.Acquire(ctx)
	if err != nil {
		return ret, err
	}
	defer conn.Release()

	query := fmt.Sprintf("SET search_path TO \"%s\", public, extensions, gis;", schema)
	_, err = conn.Exec(ctx, query)
	if err != nil {
		return ret, err
	}

	if afterConnect != nil {
		if err := afterConnect(ctx, conn.Conn()); err != nil {
			return ret, err
		}
	}

	tx, err := conn.Begin(ctx)
	if err != nil {
		return ret, err
	}

	defer func() {
		if err != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	ret, err = fn(ctx, tx)
	if err != nil {
		return ret, err
	}

	if err := tx.Commit(ctx); err != nil {
		return ret, fmt.Errorf("commit tenant tx: %w", err)
	}

	return ret, nil
}

/*
 Utility functions
*/

func (p *Pool) WithTenantSchema[K any](ctx context.Context, tenantId int64, fn func(ctx context.Context, tx pgx.Tx) (K, error)) (K, error) {
	return p.WithSchema(ctx, migrate.ConvertTenantIdToSchemaName(tenantId), fn, func(ctx context.Context, conn *pgx.Conn) error {
		// Resolve PostGIS types after the tenant search_path is set.
		if _, registered := conn.TypeMap().TypeForName("geometry"); !registered {
			if err := pgxgeom.Register(ctx, conn); err != nil {
				return fmt.Errorf("register PostGIS types: %w", err)
			}
		}
		return registerCustomTypes(conn, []string{
			"incident_status",
			"navigation_status",
			"policy_action",
			"task_status",
			"terminal_type",
			"vessel_type",
		})
	})
}

func (p *Pool) WithRootSchema[K any](ctx context.Context, fn func(ctx context.Context, tx pgx.Tx) (K, error)) (K, error) {
	return p.WithSchema(ctx, "root", fn, nil)
}

// CreateTenantSchema initializes the base multitenant schema with the schema name.
func (p *Pool) CreateTenantSchema(tenantId int64) error {
	migrator, err := migrate.NewTenant(p.config, migrate.ConvertTenantIdToSchemaName(tenantId))
	if err != nil {
		return err
	}
	defer func(migrator *migrate.TenantMigrator) { _ = migrator.Close() }(migrator)

	if err := migrator.CreateSchema(); err != nil {
		return err
	}
	return migrator.Up()
}
