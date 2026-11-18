package migrate

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/anchoranger/harbour/internal/env"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

type SchemaType string

const (
	rootSchema        SchemaType = "root"
	multitenantSchema SchemaType = "multitenant"
)

type Migrator interface {
	// CreateSchema creates a schema with the given name.
	CreateSchema() error

	// Up runs all available up migrations.
	Up() error

	// Down runs all down migrations.
	Down() error

	// Version returns the current migration version.
	Version() error

	// Close releases resources held by the DB connection.
	Close() error
}

type RootMigrator struct {
	db     *sql.DB
	schema string
}

type TenantMigrator struct {
	db     *sql.DB
	schema string
}

type FullRootMigrator struct {
	*RootMigrator
	TenantMigrators []*TenantMigrator
}

func open(dbConfig env.DatabaseConfig, schema string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dbConfig.AsPostgresDsn())
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(fmt.Sprintf("SET search_path TO \"%s\", public, extensions, gis;", schema))
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

func createSchema(db *sql.DB, schema string) error {
	if db == nil {
		return errors.New("db is nil")
	}

	_, err := db.Exec(fmt.Sprintf("CREATE SCHEMA IF NOT EXISTS %s;", schema))
	return err
}

func up(db *sql.DB, schema SchemaType) error {
	if db == nil {
		return errors.New("db is nil")
	}

	goose.SetBaseFS(SchemaFS)

	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}

	return goose.Up(db, fmt.Sprintf("schema/%s", schema))
}

func down(db *sql.DB, schema SchemaType) error {
	if db == nil {
		return errors.New("db is nil")
	}

	goose.SetBaseFS(SchemaFS)

	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}

	return goose.Down(db, fmt.Sprintf("schema/%s", schema))
}

func version(db *sql.DB, schema SchemaType) error {
	if db == nil {
		return errors.New("db is nil")
	}

	goose.SetBaseFS(SchemaFS)

	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}

	return goose.Version(db, fmt.Sprintf("schema/%s", schema))
}

func NewRoot(dbConfig env.DatabaseConfig) (*RootMigrator, error) {
	db, err := open(dbConfig, "root")
	if err != nil {
		return nil, err
	}

	return &RootMigrator{db, "root"}, nil
}

func NewTenant(dbConfig env.DatabaseConfig, schema string) (*TenantMigrator, error) {
	db, err := open(dbConfig, schema)
	if err != nil {
		return nil, err
	}

	return &TenantMigrator{db, schema}, nil
}

func NewFullRoot(dbConfig env.DatabaseConfig) (*FullRootMigrator, error) {
	root, err := NewRoot(dbConfig)
	if err != nil {
		return nil, err
	}

	tenants := root.GetTenantSchemas()
	migrators := make([]*TenantMigrator, len(tenants))
	for i, tenant := range tenants {
		migrator, err := NewTenant(dbConfig, tenant)
		if err != nil {
			for _, migrator := range migrators {
				_ = migrator.Close()
			}
			_ = root.Close()

			return nil, err
		}

		migrators[i] = migrator
	}

	return &FullRootMigrator{root, migrators}, nil
}

func ConvertTenantIdToSchemaName(tenantId int64) string {
	return fmt.Sprintf("t%d", tenantId)
}

func (m *RootMigrator) GetTenantSchemas() []string {
	var tenants []string

	rows, err := m.db.Query("select id from tenants")
	if err != nil {
		return tenants
	}
	defer func(rows *sql.Rows) { _ = rows.Close() }(rows)

	for rows.Next() {
		var tenantId int64
		if err := rows.Scan(&tenantId); err != nil {
			return tenants
		}
		tenants = append(tenants, ConvertTenantIdToSchemaName(tenantId))
	}
	return tenants
}

func (m *RootMigrator) CreateSchema() error {
	return createSchema(m.db, m.schema)
}

func (m *TenantMigrator) CreateSchema() error {
	return createSchema(m.db, m.schema)
}

func (m *FullRootMigrator) CreateSchema() error {
	if err := m.RootMigrator.CreateSchema(); err != nil {
		return err
	}

	for _, migrator := range m.TenantMigrators {
		if err := migrator.CreateSchema(); err != nil {
			return err
		}
	}

	return nil
}

func (m *RootMigrator) Up() error {
	return up(m.db, rootSchema)
}

func (m *TenantMigrator) Up() error {
	return up(m.db, multitenantSchema)
}

func (m *FullRootMigrator) Up() error {
	if err := m.RootMigrator.Up(); err != nil {
		return err
	}

	for _, migrator := range m.TenantMigrators {
		if err := migrator.Up(); err != nil {
			return err
		}
	}

	return nil
}

func (m *RootMigrator) Down() error {
	return down(m.db, rootSchema)
}

func (m *TenantMigrator) Down() error {
	return down(m.db, multitenantSchema)
}

func (m *FullRootMigrator) Down() error {
	for _, migrator := range m.TenantMigrators {
		if err := migrator.Down(); err != nil {
			return err
		}
	}

	return m.RootMigrator.Down()
}

func (m *RootMigrator) Version() error {
	return version(m.db, rootSchema)
}

func (m *TenantMigrator) Version() error {
	return version(m.db, multitenantSchema)
}

func (m *FullRootMigrator) Version() error {
	if err := m.RootMigrator.Version(); err != nil {
		return err
	}

	for _, migrator := range m.TenantMigrators {
		if err := migrator.Version(); err != nil {
			return err
		}
	}

	return nil
}

func (m *RootMigrator) Close() error {
	return m.db.Close()
}

func (m *TenantMigrator) Close() error {
	return m.db.Close()
}

func (m *FullRootMigrator) Close() error {
	for _, migrator := range m.TenantMigrators {
		_ = migrator.Close()
	}
	return m.RootMigrator.Close()
}
