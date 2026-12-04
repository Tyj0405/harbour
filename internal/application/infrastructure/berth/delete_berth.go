package berth

import (
	"context"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	berthv1 "github.com/anchoranger/harbour/gen/harbour/berth/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (handler *BerthHandler) DeleteBerth(ctx context.Context, request *berthv1.DeleteBerthRequest) (*berthv1.DeleteBerthResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	if !userContext.CanAction(typesv1.ResourcePolicy_RESOURCE_POLICY_DELETE_INFRASTRUCTURE) {
		return nil, common.ErrUnauthorized
	}

	_, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (any, error) {
		return nil, models.New(tx).SoftDeleteBerthsByIds(ctx, []int64{request.Id})
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to soft delete berth", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	return &berthv1.DeleteBerthResponse{}, nil
}
