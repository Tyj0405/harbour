package containeryard

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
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

	containerYard, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (*models.ContainerYard, error) {
		containerYards, err := models.New(tx).GetContainerYardsByIds(ctx, []int64{request.Id})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}

		return containerYards[0], nil
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to get container yard", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	if containerYard == nil {
		return nil, common.ErrNotFound
	}

	return &container_yardv1.GetContainerYardResponse{Info: mapperpb.MapToContainerYard(containerYard)}, nil
}
