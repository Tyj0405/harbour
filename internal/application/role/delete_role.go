package role

import (
	"context"
	"errors"

	"connectrpc.com/connect/v2"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"

	rolev1 "github.com/anchoranger/harbour/gen/harbour/role/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (handler *RoleHandler) DeleteRole(ctx context.Context, request *rolev1.DeleteRoleRequest) (*rolev1.DeleteRoleResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	if !userContext.CanAction(typesv1.ResourcePolicy_RESOURCE_POLICY_DELETE_ROLE) {
		return nil, common.ErrUnauthorized
	}

	for _, role := range userContext.Roles {
		if role.Id == request.Id {
			return nil, connect.NewError(connect.CodeAlreadyExists, "You are a member of this role. You cannot delete this role.")
		}
	}

	_, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (any, error) {
		queries := models.New(tx)

		policies, err := queries.ListRolePoliciesByIds(ctx, []int64{request.Id})
		if err != nil {
			return nil, err
		}

		for _, policy := range policies {
			if policy.RolesPolicy.Action == models.PolicyActionAllow && !userContext.CanAction(typesv1.ResourcePolicy(policy.RolesPolicy.Resource)) {
				return nil, common.ErrUnauthorized
			}
		}

		return nil, queries.SoftDeleteRole(ctx, request.Id)
	})
	if errors.Is(err, common.ErrUnauthorized) {
		return nil, err
	}
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to delete role", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	return &rolev1.DeleteRoleResponse{}, nil
}
