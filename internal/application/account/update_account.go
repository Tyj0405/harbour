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
	updateUsername := slices.Contains(updatePaths, "username")
	updateEmail := slices.Contains(updatePaths, "email")
	updateDisplayName := slices.Contains(updatePaths, "display_name")
	updatePhoneNumber := slices.Contains(updatePaths, "phone_number")

	isSensitiveEdit := updateEmail || updatePhoneNumber
	if isSensitiveEdit && !userContext.IsAuthenticated(auth.AuthenticationStateFull) {
		return nil, common.ErrNeedFullAuthentication
	}

	info := request.GetInfo()
	_, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (any, error) {
		queries := models.New(tx)

		if err := queries.UpdateUser(ctx, &models.UpdateUserParams{
			ID:                  userContext.UserId,
			Username:            If(updateUsername, &info.Username, nil),
			Email:               If(updateEmail, &info.Email, nil),
			DisplayNameDoUpdate: updateDisplayName,
			DisplayName:         info.DisplayName,
			PhoneNumberDoUpdate: updatePhoneNumber,
			PhoneNumber:         info.PhoneNumber,
			HashedPassword:      nil,
		}); err != nil {
			return nil, err
		}

		if updateEmail {
			if err := queries.RemoveUserEmailCode(ctx, userContext.UserId); err != nil {
				return nil, err
			}
		}

		if updatePhoneNumber {
			if err := queries.RemoveUserSmsCode(ctx, userContext.UserId); err != nil {
				return nil, err
			}
		}

		return nil, nil
	})
	if err != nil {
		handler.logger.DebugContext(ctx, fmt.Sprintf("failed to update user info: %v", err))
		return nil, common.ErrInternal
	}

	return &accountv1.UpdateAccountResponse{}, nil
}
