package harbour

import (
	"database/sql"
	"embed"
	"fmt"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/ory/dockertest/v4"
	"github.com/pressly/goose/v3"
)

//go:embed db/migrations/*.sql
var embedMigrations embed.FS

func TestGooseMigration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	pool := dockertest.NewPoolT(t, "")

	t.Log("Setting up postgres database")
	postgres := pool.BuildAndRunT(t, "harbour-db",
		&dockertest.BuildOptions{
			ContextDir: "db",
		},
		dockertest.WithEnv([]string{
			"POSTGRES_PASSWORD=secret",
			"POSTGRES_DB=testdb",
		}))

	dsn := fmt.Sprintf("host=%s port=%s dbname=testdb user=postgres password=secret sslmode=disable",
		postgres.GetBoundIP("5432/tcp"), postgres.GetPort("5432/tcp"))
	t.Logf("dsn=\"%s\"", dsn)

	t.Log("Opening connection")
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("sql.Open failed: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})

	// Wait for PostgreSQL to be ready
	err = pool.Retry(t.Context(), 30*time.Second, func() error {
		return db.Ping()
	})
	if err != nil {
		t.Fatalf("Could not connect: %v", err)
	}

	var version string
	err = db.QueryRow("SELECT version()").Scan(&version)
	if err != nil {
		t.Fatalf("Query failed: %v", err)
	}

	t.Log("Database ready")
	t.Logf("PostgreSQL version: %s", version)

	goose.SetBaseFS(embedMigrations)

	err = goose.SetDialect("postgres")
	if err != nil {
		panic(err)
	}

	t.Log("Starting migrations")
	err = goose.Up(db, "db/migrations")
	if err != nil {
		panic(err)
	}
	t.Log("Migration completed")
}
