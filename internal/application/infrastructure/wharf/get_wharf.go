package wharf

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	mapperpb "github.com/anchoranger/harbour/internal/mapper/pb"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	wharfv1 "github.com/anchoranger/harbour/gen/harbour/wharf/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (handler *WharfHandler) GetWharf(ctx context.Context, request *wharfv1.GetWharfRequest) (*wharfv1.GetWharfResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	wharf, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (*models.Wharf, error) {
		wharfs, err := models.New(tx).GetWharfsByIds(ctx, []int64{request.Id})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}

		return wharfs[0], nil
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to get wharf", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	if wharf == nil {
		return nil, common.ErrNotFound
	}

	return &wharfv1.GetWharfResponse{Info: mapperpb.MapToWharf(wharf)}, nil
}
