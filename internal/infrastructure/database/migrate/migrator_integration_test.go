package migrate

import (
	"database/sql"
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/ory/dockertest/v4"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/anchoranger/harbour/internal/env"
)

const (
	testDbName   = "testdb"
	testUsername = "postgres"
	testPassword = "secret"
)

func createTestDatabase(t *testing.T, pool dockertest.Pool) env.DatabaseConfig {
	postgres := pool.RunT(t, "postgis/postgis",
		dockertest.WithTag("18-3.7-alpine"),
		dockertest.WithEnv([]string{
			fmt.Sprintf("POSTGRES_USER=%s", testUsername),
			fmt.Sprintf("POSTGRES_PASSWORD=%s", testPassword),
			fmt.Sprintf("POSTGRES_DB=%s", testDbName),
		}))

	port, _ := strconv.ParseUint(postgres.GetPort("5432/tcp"), 10, 16)
	return env.DatabaseConfig{
		Host:     postgres.GetBoundIP("5432/tcp"),
		Port:     uint16(port),
		Name:     testDbName,
		User:     testUsername,
		SslMode:  "disable",
		Password: testPassword,
	}
}

func createMigrators(dbConfig env.DatabaseConfig) (*RootMigrator, *TenantMigrator, error) {
	root, err := NewRoot(dbConfig)
	if err != nil {
		return nil, nil, err
	}

	tenant, err := NewTenant(dbConfig, "t0")
	if err != nil {
		_ = root.Close()
		return nil, nil, err
	}

	return root, tenant, err
}

func TestMigrate(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	pool := dockertest.NewPoolT(t, "")

	t.Log("Creating PostgreSQL instance")
	dbConfig := createTestDatabase(t, pool)
	t.Logf("connection config: %v", dbConfig)

	var (
		db  *sql.DB
		err error
	)

	t.Log("Waiting PostgreSQL to be ready")
	if err := pool.Retry(t.Context(), 30*time.Second, func() error {
		db, err = sql.Open("pgx", dbConfig.AsPostgresDsn())
		return db.Ping()
	}); err != nil {
		t.Fatalf("Could not connect: %v", err)
	}

	// Query PostgreSQL version
	var version string
	if err := db.QueryRow("SELECT version()").Scan(&version); err != nil {
		t.Fatalf("Query failed: %v", err)
	}
	t.Logf("PostgreSQL version: %s", version)

	t.Log("Creating Migrators")
	rootMigrator, tenantMigrator, err := createMigrators(dbConfig)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = rootMigrator.Close()
		_ = tenantMigrator.Close()
	})

	var rowCount int64
	t.Log("Running root migrations")
	if err := rootMigrator.CreateSchema(); err != nil {
		t.Fatalf("Root schema create fail")
	}
	if err := rootMigrator.Up(); err != nil {
		t.Fatalf("Root up failed: %v", err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = $1", "root").Scan(&rowCount); err != nil {
		t.Fatalf("Query failed: %v", err)
	}
	t.Logf("Root table count version: %d", rowCount)
	if err := rootMigrator.Version(); err != nil {
		t.Fatalf("Root version failed: %v", err)
	}
	if err := rootMigrator.Down(); err != nil {
		t.Fatalf("Root down failed: %v", err)
	}

	t.Log("Running tenant migrations")
	if err := tenantMigrator.CreateSchema(); err != nil {
		t.Fatalf("Tenant schema create fail")
	}
	if err := tenantMigrator.Up(); err != nil {
		t.Fatalf("Tenant up failed: %v", err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = $1", "t0").Scan(&rowCount); err != nil {
		t.Fatalf("Query failed: %v", err)
	}
	t.Logf("Tenant table count version: %d", rowCount)
	if err := tenantMigrator.Version(); err != nil {
		t.Fatalf("Tenant version failed: %v", err)
	}
	if err := tenantMigrator.Down(); err != nil {
		t.Fatalf("Tenant down failed: %v", err)
	}
}
