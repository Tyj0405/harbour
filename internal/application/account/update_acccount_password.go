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

	jwtVersion, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (int32, error) {
		queries := models.New(tx)

		if err := queries.UpdateUser(ctx, &models.UpdateUserParams{
			ID:                  userContext.UserId,
			Username:            nil,
			Email:               nil,
			DisplayNameDoUpdate: false,
			DisplayName:         nil,
			PhoneNumberDoUpdate: false,
			PhoneNumber:         nil,
			HashedPassword:      &hashedPassword,
		}); err != nil {
			return 0, err
		}

		return queries.BumpJwtVersion(ctx, userContext.UserId)
	})
	if err != nil {
		handler.logger.DebugContext(ctx, fmt.Sprintf("failed to update user password: %v", err))
		return nil, common.ErrInternal
	}

	access, refresh, err := handler.authManager.Generate(ctx, auth.UserClaims{
		TenantId:            userContext.TenantId,
		UserId:              userContext.UserId,
		JwtVersion:          jwtVersion,
		AuthenticationState: auth.AuthenticationStateFull,
	})
	if err != nil {
		handler.logger.DebugContext(ctx, fmt.Sprintf("failed to generate new jwt token: %v", err))
		return nil, common.ErrInternal
	}

	return &accountv1.UpdateAccountPasswordResponse{
		AccessToken:  access.GetToken(),
		RefreshToken: refresh.GetToken(),
	}, nil
}
