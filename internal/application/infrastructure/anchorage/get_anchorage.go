package anchorage

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	anchoragev1 "github.com/anchoranger/harbour/gen/harbour/anchorage/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
	mapperpb "github.com/anchoranger/harbour/internal/mapper/pb"
)

func (handler *AnchorageHandler) GetAnchorage(ctx context.Context, request *anchoragev1.GetAnchorageRequest) (*anchoragev1.GetAnchorageResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	anchorage, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (*models.Anchorage, error) {
		anchorages, err := models.New(tx).GetAnchoragesByIds(ctx, []int64{request.Id})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}

		return anchorages[0], nil
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to get anchorage", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	if anchorage == nil {
		return nil, common.ErrNotFound
	}

	return &anchoragev1.GetAnchorageResponse{Info: mapperpb.MapToAnchorage(anchorage)}, nil
}
