package account

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	accountv1 "github.com/anchoranger/harbour/gen/harbour/account/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (handler *AccountHandler) DisableTotpTwoFactor(ctx context.Context, _ *accountv1.DisableTotpTwoFactorRequest) (*accountv1.DisableTotpTwoFactorResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateRefresh) {
		return nil, common.ErrUnauthenticated
	}
	if !userContext.IsAuthenticated(auth.AuthenticationStateFull) {
		return nil, common.ErrNeedFullAuthentication
	}

	_, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (any, error) {
		return nil, models.New(tx).RemoveUserAuthenticatorApp(ctx, userContext.UserId)
	})
	if err != nil {
		handler.logger.DebugContext(ctx, fmt.Sprintf("failed to remove user totp 2fa: %v", err))
		return nil, common.ErrInternal
	}

	return &accountv1.DisableTotpTwoFactorResponse{}, nil
}
