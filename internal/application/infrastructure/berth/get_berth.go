package berth

import (
	"context"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	"github.com/anchoranger/harbour/internal/repository"

	berthv1 "github.com/anchoranger/harbour/gen/harbour/berth/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
	mapperpb "github.com/anchoranger/harbour/internal/mapper/pb"
)

func (handler *BerthHandler) GetBerth(ctx context.Context, request *berthv1.GetBerthRequest) (*berthv1.GetBerthResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	berth, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (*repository.BerthResults, error) {
		return repository.New(handler.logger, tx).GetBerth(ctx, repository.GetBerthParams{
			Id:          request.Id,
			ShowDeleted: false,
			Mask:        nil,
		})
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to get berth", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	if berth == nil {
		return nil, common.ErrNotFound
	}

	return &berthv1.GetBerthResponse{Info: mapperpb.MapToBerthResult(berth)}, nil
}
