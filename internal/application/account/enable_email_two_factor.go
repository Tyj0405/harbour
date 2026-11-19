package account

import (
	"context"
	"fmt"
	"time"

	"connectrpc.com/connect/v2"
	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	accountv1 "github.com/anchoranger/harbour/gen/harbour/account/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (handler *AccountHandler) EnableEmailTwoFactor(ctx context.Context, request *accountv1.EnableEmailTwoFactorRequest) (*accountv1.EnableEmailTwoFactorResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateRefresh) {
		return nil, common.ErrUnauthenticated
	}
	if !userContext.IsAuthenticated(auth.AuthenticationStateFull) {
		return nil, common.ErrNeedFullAuthentication
	}

	n, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (int64, error) {
		queries := models.New(tx)

		n, err := queries.UseOneTimeCode(ctx, &models.UseOneTimeCodeParams{
			UserID:   userContext.UserId,
			Code:     request.Code,
			ExpireAt: time.Now().In(time.UTC),
		})
		if err != nil {
			return 0, err
		}
		if n != 0 {
			if err := queries.InsertEmailCode(ctx, userContext.UserId); err != nil {
				return n, err
			}
		}

		return n, nil
	})
	if err != nil {
		handler.logger.DebugContext(ctx, fmt.Sprintf("failed to check or enable email 2fa for account user %d: %v", userContext.UserId, err))
		return nil, common.ErrInternal
	}
	if n == 0 {
		return nil, connect.NewError(connect.CodeInvalidArgument, "invalid code")
	}

	return &accountv1.EnableEmailTwoFactorResponse{}, nil
}
