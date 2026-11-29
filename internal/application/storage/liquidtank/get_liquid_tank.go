package liquidtank

import (
	"context"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	"github.com/anchoranger/harbour/internal/repository"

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

	liquidTank, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (*repository.LiquidTankResults, error) {
		return repository.New(handler.logger, tx).GetLiquidTank(ctx, repository.GetLiquidTankParams{
			Id:          request.Id,
			ShowDeleted: false,
			Mask:        nil,
		})
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to get liquid tank", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	if liquidTank == nil {
		return nil, common.ErrNotFound
	}

	return &liquid_tankv1.GetLiquidTankResponse{Info: mapperpb.MapToLiquidTankResult(liquidTank)}, nil
}
