package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/anchoranger/harbour/internal/env"
	"github.com/anchoranger/harbour/internal/infrastructure/database/migrate"
)

type Pool struct {
	*pgxpool.Pool

	config env.DatabaseConfig
}

func New(ctx context.Context, dbConfig env.DatabaseConfig) (*Pool, error) {
	pool, err := pgxpool.New(ctx, dbConfig.AsPostgresDsn())
	if err != nil {
		return nil, err
	}

	return &Pool{pool, dbConfig}, nil
}

// BeginWithSchema creates a new transaction and automatically alter schema to the specified schema.
// schema is NOT sanitized before substitution. DO NOT USE USER INPUTTED VALUES!
func (p *Pool) BeginWithSchema(ctx context.Context, schema string) (pgx.Tx, error) {
	tx, err := p.Begin(ctx)
	if err != nil {
		return nil, err
	}

	// Can't bind param as it is DDL
	query := fmt.Sprintf("SET LOCAL search_path TO \"%s\", public, extensions, gis;", schema)
	if _, err = tx.Exec(ctx, query); err != nil {
		return nil, err
	}

	return tx, nil
}

func (p *Pool) WithSchema[K any](ctx context.Context, schema string, fn func(ctx context.Context, tx pgx.Tx) (K, error)) (K, error) {
	var ret K

	tx, err := p.BeginWithSchema(ctx, schema)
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

func ConvertTenantIdToSchemaName(tenantId int64) string {
	return fmt.Sprintf("t%d", tenantId)
}

/*
 Utility functions
*/

// BeginWithTenantSchema creates a new transaction and automatically alter schema to the tenant schema.
// See BeginWithSchema.
func (p *Pool) BeginWithTenantSchema(ctx context.Context, tenantId int64) (pgx.Tx, error) {
	return p.BeginWithSchema(ctx, ConvertTenantIdToSchemaName(tenantId))
}

func (p *Pool) WithTenantSchema[K any](ctx context.Context, tenantId int64, fn func(ctx context.Context, tx pgx.Tx) (K, error)) (K, error) {
	return p.WithSchema(ctx, ConvertTenantIdToSchemaName(tenantId), fn)
}

func (p *Pool) WithRootSchema[K any](ctx context.Context, fn func(ctx context.Context, tx pgx.Tx) (K, error)) (K, error) {
	return p.WithSchema(ctx, "root", fn)
}

// CreateTenantSchema initializes the base multitenant schema with the schema name.
func (p *Pool) CreateTenantSchema(tenantId int64) error {
	migrator, err := migrate.NewTenant(p.config, ConvertTenantIdToSchemaName(tenantId))
	if err != nil {
		return err
	}
	defer func(migrator *migrate.TenantMigrator) { _ = migrator.Close() }(migrator)

	if err := migrator.CreateSchema(); err != nil {
		return err
	}
	return migrator.Up()
}
