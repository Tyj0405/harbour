package role

import (
	"context"
	"slices"

	"github.com/icza/gox/slicesx"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	rolev1 "github.com/anchoranger/harbour/gen/harbour/role/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
	mappersql "github.com/anchoranger/harbour/internal/mapper/sql"
)

func (handler *RoleHandler) UpdateRole(ctx context.Context, request *rolev1.UpdateRoleRequest) (*rolev1.UpdateRoleResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	if !userContext.CanAction(typesv1.ResourcePolicy_RESOURCE_POLICY_EDIT_ROLE) {
		return nil, common.ErrUnauthorized
	}

	info := request.Info
	updatePaths := request.UpdateMask.Paths
	if slices.Contains(updatePaths, "policies") {
		for _, policy := range info.Policies {
			if policy.Action == typesv1.PolicyAction_POLICY_ACTION_ALLOW && !userContext.CanAction(policy.Resource) {
				return nil, common.ErrUnauthorized
			}
		}
	}

	_, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (any, error) {
		if err := models.New(tx).UpdateRole(ctx, &models.UpdateRoleParams{
			ID:              info.Id,
			Name:            models.NilableIf(info.Name, slices.Contains(updatePaths, "name")),
			Remarks:         info.Remark,
			RemarksDoUpdate: slices.Contains(updatePaths, "remark"),
		}); err != nil {
			return nil, err
		}

		if slices.Contains(updatePaths, "policies") {
			if err := MergeRolePolicies(ctx, tx, info.Id, userContext.UserId, slicesx.Props(info.Policies, func(v *typesv1.RolePolicy) *MergeRolePoliciesArguments {
				return &MergeRolePoliciesArguments{
					Resource: int64(v.Resource),
					Action:   mappersql.MapToPolicyAction(v.Action),
				}
			})); err != nil {
				return 0, err
			}
		}

		return nil, nil
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to update role", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	return &rolev1.UpdateRoleResponse{}, nil
}
