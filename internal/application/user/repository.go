package user

import (
	"context"

	"go.opentelemetry.io/otel"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
)

const mergeUserRolesStmt = `
MERGE INTO user_roles old
USING (SELECT unnest($2::bigint[]) "roles_id") new
ON old.user_id = $1 AND old.role_id = new.roles_id
WHEN NOT MATCHED BY TARGET THEN
    INSERT VALUES ($1, new.role_id)
WHEN NOT MATCHED BY SOURCE AND old.user_id = $1 THEN
    DELETE;
`

func MergeUserRoles(ctx context.Context, db models.DBTX, userId int64, roleIds []int64) error {
	ctx, span := otel.Tracer("Queries").Start(ctx, "MergeUserRoles")
	defer span.End()
	_, err := db.Exec(ctx, mergeUserRolesStmt, userId, roleIds)
	return err
}
