package user

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"

	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
	userv1 "github.com/anchoranger/harbour/gen/harbour/user/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (handler *UserHandler) UpdateUserRoles(ctx context.Context, request *userv1.UpdateUserRolesRequest) (*userv1.UpdateUserRolesResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	if userContext.UserId == request.UserId {
		if !userContext.CanAction(typesv1.ResourcePolicy_RESOURCE_POLICY_EDIT_USER) {
			return nil, common.ErrUnauthorized
		}
	} else {
		if !userContext.CanAction(typesv1.ResourcePolicy_RESOURCE_POLICY_EDIT_OTHER_USER) {
			return nil, common.ErrUnauthorized
		}
	}

	_, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (any, error) {
		policies, err := models.New(tx).ListRolePoliciesByIds(ctx, request.RoleIds)
		if err != nil {
			return nil, err
		}

		for _, policy := range policies {
			if policy.RolesPolicy.Action == models.PolicyActionAllow && !userContext.CanAction(typesv1.ResourcePolicy(policy.RolesPolicy.Resource)) {
				return nil, common.ErrUnauthorized
			}
		}

		return nil, MergeUserRoles(ctx, tx, request.UserId, request.RoleIds)
	})
	if errors.Is(err, common.ErrUnauthorized) {
		return nil, err
	}
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to update user roles", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	return &userv1.UpdateUserRolesResponse{}, nil
}
