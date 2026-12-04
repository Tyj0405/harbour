package warehouse

import (
	"context"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"

	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
	"github.com/anchoranger/harbour/internal/repository"

	warehousev1 "github.com/anchoranger/harbour/gen/harbour/warehouse/v1"
)

func (handler *WarehouseHandler) UpdateWarehouseCargos(ctx context.Context, request *warehousev1.UpdateWarehouseCargosRequest) (*warehousev1.UpdateWarehouseCargosResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	if !userContext.CanAction(typesv1.ResourcePolicy_RESOURCE_POLICY_EDIT_INFRASTRUCTURE) {
		return nil, common.ErrUnauthorized
	}

	_, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (any, error) {
		return nil, repository.New(handler.logger, tx).MergeWarehouseCargos(ctx, request.WarehouseId, request.CargoIds)
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to update warehouse cargos", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	return &warehousev1.UpdateWarehouseCargosResponse{}, nil
}
