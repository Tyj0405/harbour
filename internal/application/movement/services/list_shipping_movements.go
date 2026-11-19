package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	shippingmovementv1 "github.com/anchoranger/harbour/gen/harbour/shipping/movement/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func (s *ShippingMovementService) ListShippingMovements(ctx context.Context, tenantID int64, request *shippingmovementv1.ListShippingMovementsRequest) (*shippingmovementv1.ListShippingMovementsResponse, error) {
	currentPage := request.Pagination.Page
	pageSize := request.Pagination.PageSize
	var (
		totalCount int64
		totalPage  uint32
		results    []*shippingmovementv1.ShippingMovementSummary
	)
	_, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (any, error) {
		queries := models.New(tx)
		filters := &models.CountShippingMovementsParams{
			Ids:                request.GetId(),
			PortIds:            request.GetPortId(),
			CompanyIds:         request.GetCompanyId(),
			ShippingCompanyIds: request.GetShippingCompanyId(),
			CargoIds:           request.GetCargoId(),
			VesselIds:          request.GetVesselId(),
		}
		var err error
		totalCount, err = queries.CountShippingMovements(ctx, filters)
		if err != nil {
			return nil, fmt.Errorf("count shipping movements: %w", err)
		}
		if totalCount > 0 {
			totalPage = uint32((uint64(totalCount) + uint64(pageSize) - 1) / uint64(pageSize))
			currentPage = min(currentPage, totalPage)
		}
		rows, err := queries.ListShippingMovements(ctx, &models.ListShippingMovementsParams{
			Ids:                filters.Ids,
			PortIds:            filters.PortIds,
			CompanyIds:         filters.CompanyIds,
			ShippingCompanyIds: filters.ShippingCompanyIds,
			CargoIds:           filters.CargoIds,
			VesselIds:          filters.VesselIds,
			ResultLimit:        int32(pageSize),
			ResultOffset:       int64(uint64(currentPage-1) * uint64(pageSize)),
		})
		if err != nil {
			return nil, fmt.Errorf("list shipping movements: %w", err)
		}
		movementIDs := make([]int64, 0, len(rows))
		for _, row := range rows {
			movementIDs = append(movementIDs, row.MovementID)
		}
		items, err := loadShippingMovementItems(ctx, queries, movementIDs)
		if err != nil {
			return nil, err
		}
		results = make([]*shippingmovementv1.ShippingMovementSummary, 0, len(rows))
		for _, row := range rows {
			summary, err := movementSummaryFromRow(row, items)
			if err != nil {
				return nil, err
			}
			results = append(results, summary)
		}
		return nil, nil
	})
	if err != nil {
		return nil, err
	}
	return &shippingmovementv1.ListShippingMovementsResponse{
		Results: results,
		Pagination: &typesv1.PaginationResponse{
			NumberOfResults: uint32(len(results)),
			CurrentPage:     currentPage,
			TotalPage:       totalPage,
			TotalCount:      uint32(totalCount),
		},
	}, nil
}
