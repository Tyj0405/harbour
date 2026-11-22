package dashboard

import (
	"context"
	"os"
	"testing"

	"connectrpc.com/connect/v2"
	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	dashboardv1 "github.com/anchoranger/harbour/gen/harbour/dashboard/v1"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
	"github.com/anchoranger/harbour/internal/env"
)

func TestResourceCountsRejectIncompleteAuthentication(t *testing.T) {
	contexts := []context.Context{
		context.Background(),
		user.WithContext(context.Background(), &auth.UserAuthenticationContext{
			AuthenticationState: auth.AuthenticationStateTwoFactor,
		}),
	}
	handler := NewHandler(nil, nil)
	for _, ctx := range contexts {
		response, err := handler.GetOperationalResourceCounts(ctx, &dashboardv1.GetOperationalResourceCountsRequest{})
		if response != nil || connect.CodeOf(err) != connect.CodeUnauthenticated {
			t.Fatalf("expected unauthenticated, got %v, %v", response, err)
		}
	}
}

// This optional integration test uses temporary tables only, never application
// records. Run with TEST_DASHBOARD_DATABASE=1 and DATABASE_* configured.
func TestResourceCountsExcludeDeletedHierarchy(t *testing.T) {
	if os.Getenv("TEST_DASHBOARD_DATABASE") != "1" {
		t.Skip("set TEST_DASHBOARD_DATABASE=1 to test the SQL on PostgreSQL")
	}
	ctx := context.Background()
	config := env.LoadDatabaseConfig()
	conn, err := pgx.Connect(ctx, config.AsPostgresDsn())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	_, err = tx.Exec(ctx, `
CREATE TEMP TABLE companies (id bigint, deleted_at timestamptz) ON COMMIT DROP;
CREATE TEMP TABLE users (id bigint, deleted_at timestamptz) ON COMMIT DROP;
CREATE TEMP TABLE ports (id bigint, deleted_at timestamptz) ON COMMIT DROP;
CREATE TEMP TABLE terminals (id bigint, port_id bigint, deleted_at timestamptz) ON COMMIT DROP;
CREATE TEMP TABLE wharfs (id bigint, terminal_id bigint, deleted_at timestamptz) ON COMMIT DROP;
CREATE TEMP TABLE anchorages (id bigint, port_id bigint, deleted_at timestamptz) ON COMMIT DROP;
CREATE TEMP TABLE channels (id bigint, port_id bigint, deleted_at timestamptz) ON COMMIT DROP;
CREATE TEMP TABLE berths (id bigint, wharf_id bigint, deleted_at timestamptz) ON COMMIT DROP;
CREATE TEMP TABLE container_yards (id bigint, wharf_id bigint, deleted_at timestamptz) ON COMMIT DROP;
CREATE TEMP TABLE liquid_tanks (id bigint, wharf_id bigint, deleted_at timestamptz) ON COMMIT DROP;
CREATE TEMP TABLE warehouses (id bigint, wharf_id bigint, deleted_at timestamptz) ON COMMIT DROP;
SET LOCAL search_path TO pg_temp;
`)
	if err != nil {
		t.Fatal(err)
	}
	queries := models.New(tx)
	assertCounts := func(companies, users, infrastructure int64) {
		t.Helper()
		got, err := queries.GetOperationalResourceCounts(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if got.CompanyCount != companies || got.UserCount != users || got.InfrastructureCount != infrastructure {
			t.Fatalf("got %+v; want companies=%d users=%d infrastructure=%d", got, companies, users, infrastructure)
		}
	}
	assertCounts(0, 0, 0)
	_, err = tx.Exec(ctx, `
INSERT INTO companies VALUES (1, NULL), (2, NULL), (3, now());
INSERT INTO users VALUES (1, NULL), (2, NULL), (3, NULL), (4, now());
INSERT INTO ports VALUES (1, NULL), (2, now());
INSERT INTO terminals VALUES (1, 1, NULL), (2, 2, NULL), (3, 1, now());
INSERT INTO wharfs VALUES (1, 1, NULL), (2, 2, NULL), (3, 3, NULL), (4, 1, now());
INSERT INTO anchorages VALUES (1, 1, NULL), (2, 2, NULL), (3, 1, now());
INSERT INTO channels VALUES (1, 1, NULL), (2, 2, NULL), (3, 1, now());
INSERT INTO berths VALUES (1, 1, NULL), (2, 2, NULL), (3, 1, now());
INSERT INTO container_yards VALUES (1, 1, NULL), (2, 3, NULL), (3, 1, now());
INSERT INTO liquid_tanks VALUES (1, 1, NULL), (2, 4, NULL), (3, 1, now());
INSERT INTO warehouses VALUES (1, 1, NULL), (2, 2, NULL), (3, 1, now());
`)
	if err != nil {
		t.Fatal(err)
	}
	assertCounts(2, 3, 9)
	if _, err := tx.Exec(ctx, `UPDATE ports SET deleted_at = now() WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	assertCounts(2, 3, 0)
}
