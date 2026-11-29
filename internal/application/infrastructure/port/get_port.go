package port

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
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

	port, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (*models.Port, error) {
		ports, err := models.New(tx).GetPortsByIds(ctx, []int64{request.Id})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}

		return ports[0], nil
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to get port", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	if port == nil {
		return nil, common.ErrNotFound
	}

	return &portv1.GetPortResponse{Info: mapperpb.MapToPort(port)}, nil
}
