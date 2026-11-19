package services

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	movementv1 "github.com/anchoranger/harbour/gen/harbour/shipping/movement/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
	"github.com/jackc/pgx/v5"
)

// Uses connection-local temporary tables and rolls back every change.
func TestAppendMovementCargos(t *testing.T) {
	dsn := os.Getenv("MOVEMENT_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set MOVEMENT_TEST_DATABASE_URL for PostgreSQL integration test")
	}
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, `CREATE TEMP TABLE shipping_labels(id bigint PRIMARY KEY);
 CREATE TEMP TABLE vessels(id bigint PRIMARY KEY);
 CREATE TEMP TABLE cargos(id bigint PRIMARY KEY);
 CREATE TEMP TABLE files(id bigint PRIMARY KEY);
 INSERT INTO shipping_labels VALUES (1); INSERT INTO vessels VALUES (1),(2);
 INSERT INTO cargos VALUES (1),(2),(3); INSERT INTO files VALUES (1),(2);`)
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"onloading", "unloading"} {
		data, err := os.ReadFile("../../../../db/multitenant/cargo/" + kind + ".sql")
		if err != nil {
			t.Fatal(err)
		}
		ddl := strings.SplitN(string(data), "-- name:", 2)[0]
		_, err = tx.Exec(ctx, strings.ReplaceAll(ddl, "CREATE TABLE", "CREATE TEMP TABLE"))
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, typ := range []typesv1.ShippingMovementType{typesv1.ShippingMovementType_SHIPPING_MOVEMENT_TYPE_ONLOADING, typesv1.ShippingMovementType_SHIPPING_MOVEMENT_TYPE_UNLOADING} {
		kind := "onloading"
		if typ == typesv1.ShippingMovementType_SHIPPING_MOVEMENT_TYPE_UNLOADING {
			kind = "unloading"
		}
		t.Run(kind, func(t *testing.T) {
			submit := func(vessel, cargo, file int64, remarks string) error {
				nested, e := tx.Begin(ctx)
				if e != nil {
					return e
				}
				defer nested.Rollback(ctx)
				e = createMovement(ctx, models.New(nested), 1, typ, vessel, &remarks, []*movementv1.AttachedShippingMovementItem{{CargoId: cargo, Remarks: &remarks, Images: []*typesv1.ImageEvidenceAttachment{{FileId: file}}}})
				if e != nil {
					return e
				}
				return nested.Commit(ctx)
			}
			if err := submit(1, 1, 1, "first"); err != nil {
				t.Fatal(err)
			}
			if err := submit(1, 2, 2, "second"); err != nil {
				t.Fatal(err)
			}
			if err := submit(1, 1, 1, "duplicate"); !errors.Is(err, ErrDuplicateCargo) {
				t.Fatalf("duplicate: %v", err)
			}
			if err := submit(2, 3, 2, "wrong vessel"); !errors.Is(err, ErrMovementVesselMismatch) {
				t.Fatalf("vessel mismatch: %v", err)
			}
			var count int
			if err := tx.QueryRow(ctx, "SELECT count(*) FROM "+kind+"_list_items").Scan(&count); err != nil || count != 2 {
				t.Fatalf("items: %d %v", count, err)
			}
			if err := tx.QueryRow(ctx, "SELECT count(*) FROM "+kind+"_list_item_images").Scan(&count); err != nil || count != 2 {
				t.Fatalf("photos: %d %v", count, err)
			}
			var remarks string
			if err := tx.QueryRow(ctx, "SELECT remarks FROM "+kind+"_labels WHERE shipping_label_id=1").Scan(&remarks); err != nil || remarks != "first" {
				t.Fatalf("header overwritten: %q %v", remarks, err)
			}
			if err := tx.QueryRow(ctx, "SELECT remarks FROM "+kind+"_list_items WHERE cargo_id=2").Scan(&remarks); err != nil || remarks != "second" {
				t.Fatalf("item remarks: %q %v", remarks, err)
			}
			if _, err := tx.Exec(ctx, "UPDATE "+kind+"_labels SET deleted_at=CURRENT_TIMESTAMP"); err != nil {
				t.Fatal(err)
			}
			// A failed recreation must retain the tombstone, old items and links.
			if err := submit(2, 3, 999, "invalid attachment"); err == nil {
				t.Fatal("expected invalid attachment to fail")
			}
			var deleted bool
			if err := tx.QueryRow(ctx, "SELECT deleted_at IS NOT NULL FROM "+kind+"_labels WHERE shipping_label_id=1").Scan(&deleted); err != nil || !deleted {
				t.Fatalf("failed restart changed deletion state: %v %v", deleted, err)
			}
			if err := tx.QueryRow(ctx, "SELECT count(*) FROM "+kind+"_list_items").Scan(&count); err != nil || count != 2 {
				t.Fatalf("failed restart removed items: %d %v", count, err)
			}
			if err := tx.QueryRow(ctx, "SELECT count(*) FROM "+kind+"_list_item_images").Scan(&count); err != nil || count != 2 {
				t.Fatalf("failed restart removed attachments: %d %v", count, err)
			}
			// Reusing a cargo from the deleted record must not hit its old unique key.
			if err := submit(2, 1, 2, "recreated"); err != nil {
				t.Fatalf("recreate with a different vessel: %v", err)
			}
			var vesselID int64
			if err := tx.QueryRow(ctx, "SELECT vessel_id, remarks, deleted_at IS NOT NULL FROM "+kind+"_labels WHERE shipping_label_id=1").Scan(&vesselID, &remarks, &deleted); err != nil || vesselID != 2 || remarks != "recreated" || deleted {
				t.Fatalf("recreated header: vessel=%d remarks=%s deleted=%v err=%v", vesselID, remarks, deleted, err)
			}
			if err := tx.QueryRow(ctx, "SELECT count(*) FROM "+kind+"_list_items").Scan(&count); err != nil || count != 1 {
				t.Fatalf("old cargo resurfaced: %d %v", count, err)
			}
			var fileID int64
			if err := tx.QueryRow(ctx, "SELECT file_id FROM "+kind+"_list_item_images").Scan(&fileID); err != nil || fileID != 2 {
				t.Fatalf("new attachment: %d %v", fileID, err)
			}
			if err := tx.QueryRow(ctx, "SELECT count(*) FROM files").Scan(&count); err != nil || count != 2 {
				t.Fatalf("uploaded files were deleted: %d %v", count, err)
			}
			if err := submit(2, 3, 1, "append after restart"); err != nil {
				t.Fatalf("append after restart: %v", err)
			}
			if err := submit(1, 2, 1, "wrong vessel after restart"); !errors.Is(err, ErrMovementVesselMismatch) {
				t.Fatalf("vessel mismatch after restart: %v", err)
			}
			// Photos and remarks remain optional when creating a replacement.
			if err := deleteMovement(ctx, models.New(tx), 1, typ, true); err != nil {
				t.Fatal(err)
			}
			if err := createMovement(ctx, models.New(tx), 1, typ, 1, nil, []*movementv1.AttachedShippingMovementItem{{CargoId: 2}}); err != nil {
				t.Fatalf("restart without photos: %v", err)
			}
			if err := tx.QueryRow(ctx, "SELECT count(*) FROM "+kind+"_list_item_images").Scan(&count); err != nil || count != 0 {
				t.Fatalf("old photos resurfaced: %d %v", count, err)
			}
			var remarksCleared bool
			if err := tx.QueryRow(ctx, "SELECT remarks IS NULL FROM "+kind+"_labels WHERE shipping_label_id=1").Scan(&remarksCleared); err != nil || !remarksCleared {
				t.Fatalf("old remarks resurfaced: %v %v", remarksCleared, err)
			}
		})
	}
}
