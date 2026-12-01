package account

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	mapperpb "github.com/anchoranger/harbour/internal/mapper/pb"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	accountv1 "github.com/anchoranger/harbour/gen/harbour/account/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (handler *AccountHandler) ViewAccountLoginHistory(ctx context.Context, request *accountv1.ViewAccountLoginHistoryRequest) (*accountv1.ViewAccountLoginHistoryResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateRefresh) {
		return nil, common.ErrUnauthenticated
	}

	records, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) ([]*models.UserAuthRecord, error) {
		return models.New(tx).GetUserAuthRecords(ctx, models.GetUserAuthRecordsParams{
			UserID:               userContext.UserId,
			OrderByCreatedAtAsc:  request.Sorting.GetCreatedAt() == typesv1.SortOrder_SORT_ORDER_ASCENDING,
			OrderByCreatedAtDesc: request.Sorting.GetCreatedAt() == typesv1.SortOrder_SORT_ORDER_DESCENDING,
		})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return &accountv1.ViewAccountLoginHistoryResponse{History: []*typesv1.UserLoginHistory{}}, nil
	}
	if err != nil {
		handler.logger.DebugContext(ctx, fmt.Sprintf("failed to retrieve user login history: %v", err))
		return nil, common.ErrInternal
	}

	return &accountv1.ViewAccountLoginHistoryResponse{History: mapperpb.MapToUserLoginHistory(records)}, nil
}
