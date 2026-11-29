package port

import (
	"context"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	"github.com/anchoranger/harbour/internal/repository"

	portv1 "github.com/anchoranger/harbour/gen/harbour/port/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
	mapperpb "github.com/anchoranger/harbour/internal/mapper/pb"
)

func (handler *PortHandler) GetPort(ctx context.Context, request *portv1.GetPortRequest) (*portv1.GetPortResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	port, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (*repository.PortResults, error) {
		return repository.New(handler.logger, tx).GetPort(ctx, repository.GetPortParams{
			Id:          request.Id,
			ShowDeleted: false,
			Mask:        request.ReadMask,
		})
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to get port", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	if port == nil {
		return nil, common.ErrNotFound
	}

	return &portv1.GetPortResponse{Info: mapperpb.MapToPortResult(port)}, nil
}
