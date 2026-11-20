package role

import (
	"context"

	"github.com/icza/gox/slicesx"
	"go.opentelemetry.io/otel"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
)

const mergeRolePoliciesStmt = `
MERGE INTO roles_policies old
USING (SELECT unnest($3::bigint[]) "resource", unnest($4::policy_action[]) "action") new
ON old.role_id = $1 AND old.resource = new.resource
WHEN NOT MATCHED BY TARGET THEN
    INSERT
    VALUES ($1, new.resource, new.action, $2)
WHEN MATCHED THEN
    UPDATE
    SET action = new.action
WHEN NOT MATCHED BY SOURCE AND old.role_id = $1 THEN
    DELETE;
`

type MergeRolePoliciesArguments struct {
	Resource int64
	Action   models.PolicyAction
}

func MergeRolePolicies(ctx context.Context, db models.DBTX, roleId, userId int64, args []*MergeRolePoliciesArguments) error {
	ctx, span := otel.Tracer("Queries").Start(ctx, "MergeRolePolicies")
	defer span.End()

	resources := slicesx.Props(args, func(v *MergeRolePoliciesArguments) int64 { return v.Resource })
	actions := slicesx.Props(args, func(v *MergeRolePoliciesArguments) models.PolicyAction { return v.Action })
	_, err := db.Exec(ctx, mergeRolePoliciesStmt, roleId, userId, resources, actions)
	return err
}
