package user

import (
	"context"
	"fmt"

	"github.com/alexedwards/argon2id"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
	userv1 "github.com/anchoranger/harbour/gen/harbour/user/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (handler *UserHandler) UpdateUserPassword(ctx context.Context, request *userv1.UpdateUserPasswordRequest) (*userv1.UpdateUserPasswordResponse, error) {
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

	hashedPassword, err := argon2id.CreateHash(request.Password, argon2id.DefaultParams)
	if err != nil {
		handler.logger.DebugContext(ctx, fmt.Sprintf("failed to hash password: %v", err))
		return nil, common.ErrInternal
	}

	_, err = handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (any, error) {
		return nil, models.New(tx).UpdateUser(ctx, &models.UpdateUserParams{
			ID:                  request.UserId,
			Username:            nil,
			Email:               nil,
			DisplayName:         nil,
			PhoneNumber:         nil,
			HashedPassword:      &hashedPassword,
			DisplayNameDoUpdate: false,
			PhoneNumberDoUpdate: false,
		})
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to update user password", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	return &userv1.UpdateUserPasswordResponse{}, nil
}
