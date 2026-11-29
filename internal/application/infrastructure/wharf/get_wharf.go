package wharf

import (
	"context"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	"github.com/anchoranger/harbour/internal/repository"

	mapperpb "github.com/anchoranger/harbour/internal/mapper/pb"

	wharfv1 "github.com/anchoranger/harbour/gen/harbour/wharf/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (handler *WharfHandler) GetWharf(ctx context.Context, request *wharfv1.GetWharfRequest) (*wharfv1.GetWharfResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	wharf, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (*repository.WharfResults, error) {
		return repository.New(handler.logger, tx).GetWharf(ctx, repository.GetWharfParams{
			Id:          request.Id,
			ShowDeleted: false,
			Mask:        nil,
		})
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to get wharf", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	if wharf == nil {
		return nil, common.ErrNotFound
	}

	return &wharfv1.GetWharfResponse{Info: mapperpb.MapToWharfResult(wharf)}, nil
}
