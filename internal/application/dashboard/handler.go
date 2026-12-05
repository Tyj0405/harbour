package dashboard

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"
	"go.uber.org/zap"
	"google.golang.org/protobuf/types/known/timestamppb"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	dashboardv1 "github.com/anchoranger/harbour/gen/harbour/dashboard/v1"
	"github.com/anchoranger/harbour/gen/harbour/dashboard/v1/dashboardv1connect"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
	"github.com/anchoranger/harbour/internal/infrastructure/database"
)

type Handler struct {
	dashboardv1connect.UnimplementedUserDashboardServiceHandler
	dashboardv1connect.UnimplementedDashboardServiceHandler
	pool   *database.Pool
	logger *otelzap.Logger
}

func NewHandler(pool *database.Pool, logger *otelzap.Logger) *Handler {
	return &Handler{pool: pool, logger: logger}
}

func (handler *Handler) GetOperationalResourceCounts(ctx context.Context, _ *dashboardv1.GetOperationalResourceCountsRequest) (*dashboardv1.GetOperationalResourceCountsResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateRefresh) {
		return nil, common.ErrUnauthenticated
	}
	counts, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (*models.GetOperationalResourceCountsRow, error) {
		return models.New(tx).GetOperationalResourceCounts(ctx)
	})
	if err != nil {
		handler.logger.ErrorContext(ctx, "failed to load dashboard resource counts", zap.Error(err))
		return nil, common.ErrInternal
	}
	return &dashboardv1.GetOperationalResourceCountsResponse{
		CompanyCount:        uint64(counts.CompanyCount),
		UserCount:           uint64(counts.UserCount),
		InfrastructureCount: uint64(counts.InfrastructureCount),
		GeneratedAt:         timestamppb.Now(),
	}, nil
}
