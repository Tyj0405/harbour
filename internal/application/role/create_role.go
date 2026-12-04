package role

import (
	"context"

	"github.com/icza/gox/slicesx"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	mappersql "github.com/anchoranger/harbour/internal/mapper/sql"

	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	rolev1 "github.com/anchoranger/harbour/gen/harbour/role/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (handler *RoleHandler) CreateRole(ctx context.Context, request *rolev1.CreateRoleRequest) (*rolev1.CreateRoleResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	if !userContext.CanAction(typesv1.ResourcePolicy_RESOURCE_POLICY_CREATE_ROLE) {
		return nil, common.ErrUnauthorized
	}

	info := request.Info
	for _, policy := range info.Policies {
		if policy.Action == typesv1.PolicyAction_POLICY_ACTION_ALLOW && !userContext.CanAction(policy.Resource) {
			return nil, common.ErrUnauthorized
		}
	}

	roleId, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (int64, error) {
		roleId, err := models.New(tx).InsertRole(ctx, &models.InsertRoleParams{
			Name:      info.Name,
			Remarks:   info.Remark,
			CreatedBy: userContext.UserId,
		})
		if err != nil {
			return 0, err
		}

		if err := MergeRolePolicies(ctx, tx, roleId, userContext.UserId, slicesx.Props(info.Policies, func(v *typesv1.RolePolicy) *MergeRolePoliciesArguments {
			return &MergeRolePoliciesArguments{
				Resource: int64(v.Resource),
				Action:   mappersql.MapToPolicyAction(v.Action),
			}
		})); err != nil {
			return 0, err
		}

		return roleId, nil
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to create role", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	return &rolev1.CreateRoleResponse{CreatedId: roleId}, nil
}
