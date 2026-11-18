package vessel

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	mapperpb "github.com/anchoranger/harbour/internal/mapper/pb"

	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
	"github.com/anchoranger/harbour/internal/mapper"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	vesselv1 "github.com/anchoranger/harbour/gen/harbour/vessel/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (handler *VesselHandler) ListVessels(ctx context.Context, request *vesselv1.ListVesselsRequest) (*vesselv1.ListVesselsResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateRefresh) {
		return nil, common.ErrUnauthenticated
	}

	var (
		currentPage = request.Pagination.Page
		totalPage   uint32
		total       int64
	)

	rows, err := handler.pool.WithTenantSchema(ctx, userContext.TenantId, func(ctx context.Context, tx pgx.Tx) ([]*models.ListVesselsRow, error) {
		queries := models.New(tx)

		total, err := queries.CountVessel(ctx)
		if err != nil {
			return nil, err
		}
		if total == 0 {
			totalPage = 0
			currentPage = 1
			return []*models.ListVesselsRow{}, nil
		}

		totalPage = uint32(total-1)/request.Pagination.PageSize + 1
		currentPage = min(currentPage, totalPage)
		currentPage = max(currentPage, 1)

		return queries.ListVessels(ctx, &models.ListVesselsParams{
			Offset: int32((currentPage - 1) * request.Pagination.PageSize),
			Limit:  int32(request.Pagination.PageSize),
		})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return &vesselv1.ListVesselsResponse{
			Results: []*typesv1.Vessel{},
			Pagination: &typesv1.PaginationResponse{
				NumberOfResults: 0,
				CurrentPage:     1,
				TotalPage:       0,
				TotalCount:      0,
			},
		}, nil
	}
	if err != nil {
		handler.logger.DebugContext(ctx, fmt.Sprintf("failed to list vessels: %v", err))
		return nil, common.ErrInternal
	}

	return &vesselv1.ListVesselsResponse{
		Results: mapper.MapMany(rows, func(in *models.ListVesselsRow) (out *typesv1.Vessel) {
			return mapperpb.MapToVessel(&in.Vessel, &in.VesselNavigationStatus, mapperpb.MapToVesselParams{
				AnchorageName:    in.AnchorageName,
				ChannelName:      in.ChannelName,
				BerthName:        in.BerthName,
				OwnerCompanyName: in.OwnerCompanyName,
			})
		}),
		Pagination: &typesv1.PaginationResponse{
			NumberOfResults: uint32(len(rows)),
			CurrentPage:     currentPage,
			TotalPage:       totalPage,
			TotalCount:      uint32(total),
		},
	}, nil
}
