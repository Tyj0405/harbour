package port

import (
	"context"

	"github.com/icza/gox/slicesx"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"

	"github.com/anchoranger/harbour/internal/repository"

	portv1 "github.com/anchoranger/harbour/gen/harbour/port/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
	mapperpb "github.com/anchoranger/harbour/internal/mapper/pb"
)

func (handler *PortHandler) ListPorts(ctx context.Context, request *portv1.ListPortsRequest) (*portv1.ListPortsResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	pagination, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) (repository.Pagination[*repository.PortResults], error) {
		return repository.New(handler.logger, tx).ListPorts(ctx, repository.ListPortParams{
			Query:       request.Filter.Query,
			ShowDeleted: false,
			Mask:        request.ReadMask,
			Pagination:  repository.NewPaginationFromRequest(request.Pagination, repository.NewPagination(1, 50)),
		})
	})
	if err != nil {
		handler.logger.DebugContext(ctx, "failed to list ports", zap.Error(err), zap.Any("user_context", userContext), zap.Any("request", request))
		return nil, common.ErrInternal
	}

	return &portv1.ListPortsResponse{
		Results: slicesx.Props(pagination.Results, func(v *repository.PortResults) *typesv1.Port {
			return mapperpb.MapToPortResult(v)
		}),
		Pagination: &typesv1.PaginationResponse{
			NumberOfResults: pagination.NumberOfResultsu32(),
			CurrentPage:     pagination.Pageu32(),
			TotalPage:       pagination.TotalPageu32(),
			TotalCount:      pagination.Totalu32(),
		},
	}, nil
}
