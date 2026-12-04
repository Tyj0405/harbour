package user

import (
	"context"
	"slices"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
	userv1 "github.com/anchoranger/harbour/gen/harbour/user/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (handler *UserHandler) UpdateUser(ctx context.Context, request *userv1.UpdateUserRequest) (*userv1.UpdateUserResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	info := request.Info
	updatePaths := request.UpdateMask.Paths
	if userContext.UserId == info.Id {
		if !userContext.CanAction(typesv1.ResourcePolicy_RESOURCE_POLICY_EDIT_USER) {
			return nil, common.ErrUnauthorized
		}
	} else {
		if !userContext.CanAction(typesv1.ResourcePolicy_RESOURCE_POLICY_EDIT_OTHER_USER) {
			return nil, common.ErrUnauthorized
		}
	}

	_, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (any, error) {
		return nil, models.New(tx).UpdateUser(ctx, &models.UpdateUserParams{
			ID:                  info.Id,
			Username:            models.NilableIf(info.Username, slices.Contains(updatePaths, "username")),
			Email:               models.NilableIf(info.Email, slices.Contains(updatePaths, "email")),
			DisplayName:         info.DisplayName,
			PhoneNumber:         info.PhoneNumber,
			HashedPassword:      nil,
			DisplayNameDoUpdate: slices.Contains(updatePaths, "display_name"),
			PhoneNumberDoUpdate: slices.Contains(updatePaths, "phone_number"),
		})
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to update user", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	return &userv1.UpdateUserResponse{}, nil
}
