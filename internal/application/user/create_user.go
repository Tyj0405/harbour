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

func (handler *UserHandler) CreateUser(ctx context.Context, request *userv1.CreateUserRequest) (*userv1.CreateUserResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	if !userContext.CanAction(typesv1.ResourcePolicy_RESOURCE_POLICY_CREATE_USER) {
		return nil, common.ErrUnauthorized
	}

	info := request.Info
	hashedPassword, err := argon2id.CreateHash(info.Password, argon2id.DefaultParams)
	if err != nil {
		handler.logger.DebugContext(ctx, fmt.Sprintf("failed to hash password: %v", err))
		return nil, common.ErrInternal
	}

	userId, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (int64, error) {
		return models.New(tx).InsertUser(ctx, &models.InsertUserParams{
			Username:       info.Username,
			Email:          &info.Email,
			DisplayName:    nil,
			PhoneNumber:    nil,
			HashedPassword: &hashedPassword,
		})
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to create user", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	return &userv1.CreateUserResponse{CreatedId: userId}, nil
}
