package migrate

import (
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/ory/dockertest/v4"

	"github.com/anchoranger/harbour/internal/env"
)

const (
	testDbName   = "testdb"
	testUsername = "postgres"
	testPassword = "secret"
)

func createTestDatabase(t *testing.T, pool dockertest.Pool) env.DatabaseConfig {
	postgres := pool.BuildAndRunT(t, "harbour-db",
		&dockertest.BuildOptions{
			ContextDir: "../../../../db",
		},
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

	dbConfig := createTestDatabase(t, pool)
	rootMigrator, tenantMigrator, err := createMigrators(dbConfig)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = rootMigrator.Close()
		_ = tenantMigrator.Close()
	})

	// Wait for PostgreSQL to be ready
	if err := pool.Retry(t.Context(), 30*time.Second, func() error {
		return rootMigrator.db.Ping()
	}); err != nil {
		t.Fatalf("Could not connect: %v", err)
	}

	// Query PostgreSQL version
	var version string
	if err := rootMigrator.db.QueryRow("SELECT version()").Scan(&version); err != nil {
		t.Fatalf("Query failed: %v", err)
	}
	t.Logf("PostgreSQL version: %s", version)

	// RootMigrator tests
	if err := rootMigrator.Up(); err != nil {
		t.Fatalf("Root up failed: %v", err)
	}
	if err := rootMigrator.Version(); err != nil {
		t.Fatalf("Root version failed: %v", err)
	}
	if err := rootMigrator.Down(); err != nil {
		t.Fatalf("Root down failed: %v", err)
	}

	// TenantMigrator tests
	if err := tenantMigrator.Up(); err != nil {
		t.Fatalf("Root up failed: %v", err)
	}
	if err := tenantMigrator.Version(); err != nil {
		t.Fatalf("Root version failed: %v", err)
	}
	if err := tenantMigrator.Down(); err != nil {
		t.Fatalf("Root down failed: %v", err)
	}
}
