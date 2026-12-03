package port

import (
	"context"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	portv1 "github.com/anchoranger/harbour/gen/harbour/port/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (handler *PortHandler) GetPortsBoundingBox(ctx context.Context, request *portv1.GetPortsBoundingBoxRequest) (*portv1.GetPortsBoundingBoxResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	polygon, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) ([]byte, error) {
		return models.New(tx).GetPortsBoundingBox(ctx, models.GetPortsBoundingBoxParams{
			PortIds:         models.NilableSlice(request.PortIds),
			HideSoftDeleted: true,
		})
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to get port bounding box", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	return &portv1.GetPortsBoundingBoxResponse{Polygon: polygon}, nil
}
