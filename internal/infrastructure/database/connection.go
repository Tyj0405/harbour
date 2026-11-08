package database

import (
	"context"
	"fmt"

	"github.com/anchoranger/harbour/internal/env"
	"github.com/anchoranger/harbour/internal/infrastructure/database/migrate"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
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

func ConvertTenantIdToSchemaName(tenantId int64) string {
	return fmt.Sprintf("t%d", tenantId)
}

/*
 Utility functions
*/

// BeginWithTenant creates a new transaction and automatically alter schema to the tenant schema.
// See BeginWithSchema.
func (p *Pool) BeginWithTenant(ctx context.Context, tenantId int64) (pgx.Tx, error) {
	return p.BeginWithSchema(ctx, ConvertTenantIdToSchemaName(tenantId))
}

// CreateTenantSchema initializes the base multitenant schema with the schema name.
func (p *Pool) CreateTenantSchema(tenantId int64) error {
	migrator, err := migrate.NewTenant(p.config, ConvertTenantIdToSchemaName(tenantId))
	if err != nil {
		return err
	}
	defer func(migrator *migrate.TenantMigrator) { _ = migrator.Close() }(migrator)

	return migrator.Up()
}
