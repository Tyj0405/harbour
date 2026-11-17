package account

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	accountv1 "github.com/anchoranger/harbour/gen/harbour/account/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

const letters = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

func makeCode(length int) (string, error) {
	b := make([]byte, length)
	for i := range length {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(letters))))
		if err != nil {
			return "", err
		}
		b[i] = letters[n.Int64()]
	}

	return string(b), nil
}

func generateCodes(length, n int) ([]string, error) {
	codes := make([]string, n)
	for i := range n {
		code, err := makeCode(length)
		if err != nil {
			return nil, err
		}
		codes[i] = code
	}
	return codes, nil
}

func (handler *AccountHandler) RefreshBackupCodes(ctx context.Context, _ *accountv1.RefreshBackupCodesRequest) (*accountv1.RefreshBackupCodesResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateRefresh) {
		return nil, common.ErrUnauthenticated
	}
	if !userContext.IsAuthenticated(auth.AuthenticationStateFull) {
		return nil, common.ErrNeedFullAuthentication
	}

	// pregenerate code outside of db conn
	codes, err := generateCodes(10, 8)
	if err != nil {
		handler.logger.DebugContext(ctx, fmt.Sprintf("failed to generate backup codes: %v", err))
		return nil, common.ErrInternal
	}

	_, err = handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (any, error) {
		queries := models.New(tx)

		if err := queries.DeleteUserBackupCodes(ctx, userContext.UserId); err != nil {
			return nil, err
		}

		for _, code := range codes {
			if err = queries.InsertUserBackupCode(ctx, &models.InsertUserBackupCodeParams{
				UserID: userContext.UserId,
				Code:   code,
			}); err != nil {
				return nil, err
			}
		}

		return nil, nil
	})
	if err != nil {
		handler.logger.DebugContext(ctx, fmt.Sprintf("failed to refresh user backup codes 2fa: %v", err))
		return nil, common.ErrInternal
	}

	return &accountv1.RefreshBackupCodesResponse{}, nil
}
