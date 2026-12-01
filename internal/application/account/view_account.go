package account

import (
	"context"
	"errors"
	"fmt"

	. "github.com/icza/gox/gox"
	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/anchoranger/harbour/internal/mapper"

	mapperpb "github.com/anchoranger/harbour/internal/mapper/pb"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	accountv1 "github.com/anchoranger/harbour/gen/harbour/account/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

type userAndLogin struct {
	user  *models.User
	login []*models.UserAuthRecord
}

func (handler *AccountHandler) ViewAccount(ctx context.Context, _ *accountv1.ViewAccountRequest) (*accountv1.ViewAccountResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	result, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (*userAndLogin, error) {
		queries := models.New(tx)

		userInfo, err := queries.GetUserById(ctx, models.GetUserByIdParams{
			ID:              userContext.UserId,
			HideSoftDeleted: false,
		})
		if err != nil {
			return nil, err
		}

		login, err := queries.GetUserAuthRecords(ctx, models.GetUserAuthRecordsParams{
			UserID:               userContext.UserId,
			OrderByCreatedAtAsc:  false,
			OrderByCreatedAtDesc: true,
		})
		if err != nil {
			return nil, err
		}

		return &userAndLogin{userInfo, login}, nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		handler.logger.DebugContext(ctx, fmt.Sprintf("user not found. this should not happen: %v", err))
		return nil, common.ErrNotFound
	}
	if err != nil {
		handler.logger.DebugContext(ctx, fmt.Sprintf("failed to fetch user account %d: %v", userContext.UserId, err))
	}

	return &accountv1.ViewAccountResponse{
		Info: mapperpb.MapToUser(result.user),
		LastLoggedIn: IfFunc(len(result.login) > 0, func() *timestamppb.Timestamp {
			return timestamppb.New(result.login[0].CreatedAt)
		}, mapper.NilFunc),
	}, nil
}
