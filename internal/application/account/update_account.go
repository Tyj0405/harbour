package account

import (
	"context"
	"fmt"
	"slices"

	. "github.com/icza/gox/gox"
	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	accountv1 "github.com/anchoranger/harbour/gen/harbour/account/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (handler *AccountHandler) UpdateAccount(ctx context.Context, request *accountv1.UpdateAccountRequest) (*accountv1.UpdateAccountResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateRefresh) {
		return nil, common.ErrUnauthenticated
	}

	updatePaths := request.UpdateMask.Paths
	isSensitiveEdit := slices.Contains(updatePaths, "email") || slices.Contains(updatePaths, "phone_number")
	if isSensitiveEdit && !userContext.IsAuthenticated(auth.AuthenticationStateFull) {
		return nil, common.ErrNeedFullAuthentication
	}

	info := request.GetInfo()
	_, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (any, error) {
		return nil, models.New(tx).UpdateUser(ctx, &models.UpdateUserParams{
			ID:                  userContext.UserId,
			Username:            If(slices.Contains(updatePaths, "username"), &info.Username, nil),
			Email:               If(slices.Contains(updatePaths, "email"), &info.Email, nil),
			DisplayNameDoUpdate: slices.Contains(updatePaths, "display_name"),
			DisplayName:         info.DisplayName,
			PhoneNumberDoUpdate: slices.Contains(updatePaths, "phone_number"),
			PhoneNumber:         info.PhoneNumber,
			HashedPassword:      nil,
		})
	})
	if err != nil {
		handler.logger.DebugContext(ctx, fmt.Sprintf("failed to update user info: %v", err))
		return nil, common.ErrInternal
	}

	return &accountv1.UpdateAccountResponse{}, nil
}
