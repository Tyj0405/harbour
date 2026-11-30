package containeryard

import (
	"context"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	"github.com/anchoranger/harbour/internal/repository"

	container_yardv1 "github.com/anchoranger/harbour/gen/harbour/container_yard/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
	mapperpb "github.com/anchoranger/harbour/internal/mapper/pb"
)

func (handler *ContainerYardHandler) GetContainerYard(ctx context.Context, request *container_yardv1.GetContainerYardRequest) (*container_yardv1.GetContainerYardResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	containerYard, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (*repository.ContainerYardResults, error) {
		return repository.New(handler.logger, tx).GetContainerYard(ctx, repository.GetContainerYardParams{
			Id:          request.Id,
			ShowDeleted: false,
			Mask:        request.ReadMask,
		})
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to get container yard", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	if containerYard == nil {
		return nil, common.ErrNotFound
	}

	return &container_yardv1.GetContainerYardResponse{Info: mapperpb.MapToContainerYardResult(containerYard)}, nil
}
