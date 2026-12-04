package liquidtank

import (
	"context"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	liquid_tankv1 "github.com/anchoranger/harbour/gen/harbour/liquid_tank/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (handler *LiquidTankHandler) DeleteLiquidTank(ctx context.Context, request *liquid_tankv1.DeleteLiquidTankRequest) (*liquid_tankv1.DeleteLiquidTankResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	if !userContext.CanAction(typesv1.ResourcePolicy_RESOURCE_POLICY_DELETE_INFRASTRUCTURE) {
		return nil, common.ErrUnauthorized
	}

	_, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (any, error) {
		return nil, models.New(tx).SoftDeleteLiquidTanksByIds(ctx, []int64{request.Id})
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to soft delete liquid_tank", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	return &liquid_tankv1.DeleteLiquidTankResponse{}, nil
}
