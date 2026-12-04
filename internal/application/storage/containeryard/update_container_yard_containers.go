package containeryard

import (
	"context"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"

	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
	"github.com/anchoranger/harbour/internal/repository"

	containeryardv1 "github.com/anchoranger/harbour/gen/harbour/container_yard/v1"
)

func (handler *ContainerYardHandler) UpdateContainerYardContainers(ctx context.Context, request *containeryardv1.UpdateContainerYardContainersRequest) (*containeryardv1.UpdateContainerYardContainersResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	if !userContext.CanAction(typesv1.ResourcePolicy_RESOURCE_POLICY_EDIT_INFRASTRUCTURE) {
		return nil, common.ErrUnauthorized
	}

	_, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (any, error) {
		return nil, repository.New(handler.logger, tx).MergeContainerYardContainers(ctx, request.ContainerYardId, request.ContainerIds)
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to update container yard containers", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	return &containeryardv1.UpdateContainerYardContainersResponse{}, nil
}
