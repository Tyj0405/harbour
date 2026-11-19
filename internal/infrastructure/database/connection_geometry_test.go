package database

import (
	"context"
	"errors"
	"os"
	"strconv"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/twpayne/go-geom"

	"github.com/anchoranger/harbour/internal/env"
)

// Uses the configured database without inserting or changing application data.
func TestTenantGeometryCodec(t *testing.T) {
	if os.Getenv("TEST_POSTGIS") != "1" {
		t.Skip("set TEST_POSTGIS=1, TEST_TENANT_ID and DATABASE_* for integration testing")
	}
	tenantID, err := strconv.ParseInt(os.Getenv("TEST_TENANT_ID"), 10, 64)
	if err != nil {
		t.Fatal("TEST_TENANT_ID must be a tenant ID")
	}
	ctx := context.Background()
	pool, err := New(ctx, env.LoadDatabaseConfig())
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	for _, format := range []int16{pgx.TextFormatCode, pgx.BinaryFormatCode} {
		t.Run(strconv.Itoa(int(format)), func(t *testing.T) {
			_, err := pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (any, error) {
				var coordinate *geom.MultiPolygon
				var absent *geom.MultiPolygon
				err := tx.QueryRow(ctx, `SELECT ST_GeomFromText('MULTIPOLYGON(((0 0,1 0,1 1,0 0)))',4326), NULL::geometry`, pgx.QueryResultFormats{format, format}).Scan(&coordinate, &absent)
				if err != nil {
					return nil, err
				}
				if coordinate == nil || coordinate.NumPolygons() != 1 || coordinate.SRID() != 4326 || absent != nil {
					return nil, errors.New("unexpected geometry or NULL result")
				}
				var returned *geom.MultiPolygon
				if err := tx.QueryRow(ctx, `SELECT $1::geometry`, pgx.QueryResultFormats{format}, coordinate).Scan(&returned); err != nil {
					return nil, err
				}
				if returned == nil || returned.NumPolygons() != 1 || returned.SRID() != 4326 {
					return nil, errors.New("geometry parameter did not round trip")
				}
				return nil, nil
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}
