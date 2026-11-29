package berth

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	berthv1 "github.com/anchoranger/harbour/gen/harbour/berth/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
	mapperpb "github.com/anchoranger/harbour/internal/mapper/pb"
)

func (handler *BerthHandler) GetBerth(ctx context.Context, request *berthv1.GetBerthRequest) (*berthv1.GetBerthResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	berth, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (*models.Berth, error) {
		berths, err := models.New(tx).GetBerthsByIds(ctx, []int64{request.Id})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}

		return berths[0], nil
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to get berth", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	if berth == nil {
		return nil, common.ErrNotFound
	}

	return &berthv1.GetBerthResponse{Info: mapperpb.MapToBerth(berth)}, nil
}
