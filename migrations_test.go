package harbour

import (
	"strconv"
	"testing"
	"time"

	"github.com/ory/dockertest/v4"
)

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

	port, _ := strconv.Atoi(postgres.GetPort("5432/tcp"))
	dbArgs := DatabaseArgs{
		Host:     postgres.GetBoundIP("5432/tcp"),
		Port:     port,
		DbName:   "testdb",
		Username: "postgres",
		Password: "secret",
		Schema:   "public",
	}

	t.Log("Opening connection")
	db, err := dbArgs.Open()
	if err != nil {
		t.Fatalf("sql.Open failed: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	// Wait for PostgreSQL to be ready
	if err := pool.Retry(t.Context(), 30*time.Second, func() error {
		return db.Ping()
	}); err != nil {
		t.Fatalf("Could not connect: %v", err)
	}

	var version string
	if err := db.QueryRow("SELECT version()").Scan(&version); err != nil {
		t.Fatalf("Query failed: %v", err)
	}
	t.Logf("PostgreSQL version: %s", version)

	t.Log("Starting migrations")
	if err := Migrate(db, RootSchemaType); err != nil {
		t.Fatalf("Migration failed.")
	}
	if err := Migrate(db, MultitenantSchemaType); err != nil {
		t.Fatalf("Migration failed.")
	}
	t.Log("Migration completed")
}
