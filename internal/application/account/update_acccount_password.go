package account

import (
	"context"
	"fmt"

	"github.com/alexedwards/argon2id"
	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	accountv1 "github.com/anchoranger/harbour/gen/harbour/account/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (handler *AccountHandler) UpdateAccountPassword(ctx context.Context, request *accountv1.UpdateAccountPasswordRequest) (*accountv1.UpdateAccountPasswordResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateRefresh) {
		return nil, common.ErrUnauthenticated
	}
	if !userContext.IsAuthenticated(auth.AuthenticationStateFull) {
		return nil, common.ErrNeedFullAuthentication
	}

	hashedPassword, err := argon2id.CreateHash(request.Password, argon2id.DefaultParams)
	if err != nil {
		handler.logger.DebugContext(ctx, fmt.Sprintf("failed to hash password: %v", err))
		return nil, common.ErrInternal
	}

	_, err = handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (any, error) {
		return nil, models.New(tx).UpdateUser(ctx, &models.UpdateUserParams{
			ID:                  userContext.UserId,
			Username:            nil,
			Email:               nil,
			DisplayNameDoUpdate: false,
			DisplayName:         nil,
			PhoneNumberDoUpdate: false,
			PhoneNumber:         nil,
			HashedPassword:      &hashedPassword,
		})
	})
	if err != nil {
		handler.logger.DebugContext(ctx, fmt.Sprintf("failed to update user password: %v", err))
		return nil, common.ErrInternal
	}

	return &accountv1.UpdateAccountPasswordResponse{}, nil
}
