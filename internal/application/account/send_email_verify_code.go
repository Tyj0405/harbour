package account

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	models2 "github.com/anchoranger/harbour/internal/models"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	accountv1 "github.com/anchoranger/harbour/gen/harbour/account/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (handler *AccountHandler) SendEmailVerifyCode(ctx context.Context, _ *accountv1.SendEmailVerifyCodeRequest) (*accountv1.SendEmailVerifyCodeResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateRefresh) {
		return nil, common.ErrUnauthenticated
	}
	if !userContext.IsAuthenticated(auth.AuthenticationStateFull) {
		return nil, common.ErrNeedFullAuthentication
	}

	code, err := auth.GenerateSixDigitCode()
	if err != nil {
		handler.logger.DebugContext(ctx, fmt.Sprintf("failed to generate code: %v", err))
		return nil, common.ErrInternal
	}

	_, err = handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (any, error) {
		return models.New(tx).CreateOneTimeCode(ctx, &models.CreateOneTimeCodeParams{
			Code:     code,
			UserID:   userContext.UserId,
			ExpireAt: time.Now().Add(15 * time.Minute),
		})
	})
	if err != nil {
		handler.logger.DebugContext(ctx, fmt.Sprintf("failed to create one time code: %v", err))
		return nil, common.ErrInternal
	}

	if err := auth.SendOneTimeCodeEmail(handler.emailClient, *userContext.Email, models2.OneTimeCodeEmailContext{
		Username:     userContext.Username,
		Code:         code,
		ValidMinutes: 15,
		Reason:       "Verify 2FA Setup",
	}); err != nil {
		handler.logger.DebugContext(ctx, fmt.Sprintf("failed to send one time code email: %v", err))
		return nil, common.ErrInternal
	}

	return &accountv1.SendEmailVerifyCodeResponse{}, nil
}
