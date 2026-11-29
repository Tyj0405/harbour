package warehouse

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	mapperpb "github.com/anchoranger/harbour/internal/mapper/pb"

	warehousev1 "github.com/anchoranger/harbour/gen/harbour/warehouse/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (handler *WarehouseHandler) GetWarehouse(ctx context.Context, request *warehousev1.GetWarehouseRequest) (*warehousev1.GetWarehouseResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	warehouse, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (*models.Warehouse, error) {
		warehouses, err := models.New(tx).GetWarehousesByIds(ctx, []int64{request.Id})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}

		return warehouses[0], nil
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to get warehouse", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	if warehouse == nil {
		return nil, common.ErrNotFound
	}

	return &warehousev1.GetWarehouseResponse{Info: mapperpb.MapToWarehouse(warehouse)}, nil
}
