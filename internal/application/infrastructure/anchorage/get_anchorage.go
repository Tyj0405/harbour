package anchorage

import (
	"context"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	"github.com/anchoranger/harbour/internal/repository"

	anchoragev1 "github.com/anchoranger/harbour/gen/harbour/anchorage/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
	mapperpb "github.com/anchoranger/harbour/internal/mapper/pb"
)

func (handler *AnchorageHandler) GetAnchorage(ctx context.Context, request *anchoragev1.GetAnchorageRequest) (*anchoragev1.GetAnchorageResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	anchorage, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (*repository.AnchorageResults, error) {
		return repository.New(handler.logger, tx).GetAnchorage(ctx, repository.GetAnchorageParams{
			Id:          request.Id,
			ShowDeleted: false,
			Mask:        nil,
		})
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to get anchorage", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	if anchorage == nil {
		return nil, common.ErrNotFound
	}

	return &anchoragev1.GetAnchorageResponse{Info: mapperpb.MapToAnchorageResult(anchorage)}, nil
}
