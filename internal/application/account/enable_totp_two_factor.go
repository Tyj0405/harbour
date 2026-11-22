package account

import (
	"context"
	"fmt"

	"connectrpc.com/connect/v2"
	"github.com/jackc/pgx/v5"
	"github.com/pquerna/otp/totp"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	accountv1 "github.com/anchoranger/harbour/gen/harbour/account/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (handler *AccountHandler) EnableTotpTwoFactor(ctx context.Context, request *accountv1.EnableTotpTwoFactorRequest) (*accountv1.EnableTotpTwoFactorResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateRefresh) {
		return nil, common.ErrUnauthenticated
	}
	if !userContext.IsAuthenticated(auth.AuthenticationStateFull) {
		return nil, common.ErrNeedFullAuthentication
	}

	if !totp.Validate(request.Code, request.Secret) {
		return nil, connect.NewError(connect.CodeInvalidArgument, "totp code is invalid.")
	}

	_, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (any, error) {
		return nil, models.New(tx).InsertAuthenticationApp(ctx, &models.InsertAuthenticationAppParams{
			UserID: userContext.UserId,
			Name:   request.Name,
			Secret: request.Secret,
		})
	})
	if err != nil {
		handler.logger.DebugContext(ctx, fmt.Sprintf("failed to add totp 2fa method: %v", err))
		return nil, err
	}

	return &accountv1.EnableTotpTwoFactorResponse{}, nil
}
