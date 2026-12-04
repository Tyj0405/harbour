package user

import (
	"context"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
	userv1 "github.com/anchoranger/harbour/gen/harbour/user/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (handler *UserHandler) DeleteUser(ctx context.Context, request *userv1.DeleteUserRequest) (*userv1.DeleteUserResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	if userContext.UserId == request.Id {
		if !userContext.CanAction(typesv1.ResourcePolicy_RESOURCE_POLICY_DELETE_USER) {
			return nil, common.ErrUnauthorized
		}
	} else {
		if !userContext.CanAction(typesv1.ResourcePolicy_RESOURCE_POLICY_DELETE_OTHER_USER) {
			return nil, common.ErrUnauthorized
		}
	}

	_, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (any, error) {
		return nil, models.New(tx).SoftDeleteUser(ctx, request.Id)
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to soft delete user", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	return &userv1.DeleteUserResponse{}, nil
}
