package liquidtank

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	liquid_tankv1 "github.com/anchoranger/harbour/gen/harbour/liquid_tank/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
	mapperpb "github.com/anchoranger/harbour/internal/mapper/pb"
)

func (handler *LiquidTankHandler) GetLiquidTank(ctx context.Context, request *liquid_tankv1.GetLiquidTankRequest) (*liquid_tankv1.GetLiquidTankResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	liquidTank, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (*models.LiquidTank, error) {
		liquidTanks, err := models.New(tx).GetLiquidTanksByIds(ctx, []int64{request.Id})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}

		return liquidTanks[0], nil
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to get liquid tank", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	if liquidTank == nil {
		return nil, common.ErrNotFound
	}

	return &liquid_tankv1.GetLiquidTankResponse{Info: mapperpb.MapToLiquidTank(liquidTank)}, nil
}
