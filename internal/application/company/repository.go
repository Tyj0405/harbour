package company

import (
	"context"

	"go.opentelemetry.io/otel"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
)

const mergeCompanyAddressesStmt = `
MERGE INTO company_addresses old
USING (SELECT unnest($1::bigint[]) "address_id") new
ON old.company_id = $2 AND old.address_id = new.address_id
WHEN NOT MATCHED BY TARGET THEN
    INSERT VALUES ($2, new.address_id)
WHEN NOT MATCHED BY SOURCE AND old.company_id = $2 THEN
    DELETE;
`

// TODO: make an actual repository struct or smth

func MergeCompanyAddresses(ctx context.Context, db models.DBTX, companyId int64, addressesIds []int64) error {
	ctx, span := otel.Tracer("Queries").Start(ctx, "ListShippingAddressOptions")
	defer span.End()
	_, err := db.Exec(ctx, mergeCompanyAddressesStmt, companyId, addressesIds)
	return err
}
