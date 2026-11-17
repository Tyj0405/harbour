package account

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/anchoranger/harbour/internal/mapper"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	accountv1 "github.com/anchoranger/harbour/gen/harbour/account/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (handler *AccountHandler) ViewBackupCodes(ctx context.Context, _ *accountv1.ViewBackupCodesRequest) (*accountv1.ViewBackupCodesResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateRefresh) {
		return nil, common.ErrUnauthenticated
	}
	if !userContext.IsAuthenticated(auth.AuthenticationStateFull) {
		return nil, common.ErrNeedFullAuthentication
	}

	codes, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) ([]*models.BackupCode, error) {
		return models.New(tx).GetUserBackupCodes(ctx, userContext.UserId)
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return &accountv1.ViewBackupCodesResponse{Codes: []string{}}, nil
	}
	if err != nil {
		handler.logger.DebugContext(ctx, fmt.Sprintf("failed to get account user %d backup codes: %v", userContext.UserId, err))
	}

	return &accountv1.ViewBackupCodesResponse{Codes: mapper.MapMany(codes, func(in *models.BackupCode) string {
		return in.Code
	})}, nil
}
