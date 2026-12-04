package containeryard

import (
	"context"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	container_yardv1 "github.com/anchoranger/harbour/gen/harbour/container_yard/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (handler *ContainerYardHandler) DeleteContainerYard(ctx context.Context, request *container_yardv1.DeleteContainerYardRequest) (*container_yardv1.DeleteContainerYardResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	if !userContext.CanAction(typesv1.ResourcePolicy_RESOURCE_POLICY_DELETE_INFRASTRUCTURE) {
		return nil, common.ErrUnauthorized
	}

	_, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (any, error) {
		return nil, models.New(tx).SoftDeleteContainerYardsByIds(ctx, []int64{request.Id})
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to soft delete containeryard", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	return &container_yardv1.DeleteContainerYardResponse{}, nil
}
