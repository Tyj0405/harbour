package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	shippinglistv1 "github.com/anchoranger/harbour/gen/harbour/shipping/list/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func (s *ShippingListService) ListShippingLists(ctx context.Context, tenantID int64, request *shippinglistv1.ListShippingListsRequest) (*shippinglistv1.ListShippingListsResponse, error) {
	currentPage := request.Pagination.Page
	pageSize := request.Pagination.PageSize
	var (
		totalCount int64
		totalPage  uint32
		results    []*shippinglistv1.ShippingListSummary
	)
	_, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (struct{}, error) {
		queries := models.New(tx)
		filters := &models.CountShippingListsParams{
			Ids:                request.GetId(),
			PortIds:            request.GetPortId(),
			CompanyIds:         request.GetCompanyId(),
			ShippingCompanyIds: request.GetShippingCompanyId(),
			CargoIds:           request.GetCargoId(),
		}
		var err error
		totalCount, err = queries.CountShippingLists(ctx, filters)
		if err != nil {
			return struct{}{}, fmt.Errorf("count shipping lists: %w", err)
		}
		if totalCount > 0 {
			totalPage = uint32((uint64(totalCount) + uint64(pageSize) - 1) / uint64(pageSize))
			currentPage = min(currentPage, totalPage)
		}
		rows, err := queries.ListShippingLists(ctx, &models.ListShippingListsParams{
			Ids:                filters.Ids,
			PortIds:            filters.PortIds,
			CompanyIds:         filters.CompanyIds,
			ShippingCompanyIds: filters.ShippingCompanyIds,
			CargoIds:           filters.CargoIds,
			ResultLimit:        int32(pageSize),
			ResultOffset:       int64(uint64(currentPage-1) * uint64(pageSize)),
		})
		if err != nil {
			return struct{}{}, fmt.Errorf("list shipping lists: %w", err)
		}
		shippingListIDs := make([]int64, 0, len(rows))
		for _, row := range rows {
			shippingListIDs = append(shippingListIDs, row.ID)
		}
		relations, err := loadShippingListRelations(ctx, queries, shippingListIDs)
		if err != nil {
			return struct{}{}, err
		}
		results = make([]*shippinglistv1.ShippingListSummary, 0, len(rows))
		for _, row := range rows {
			summary, err := shippingListSummaryFromRow(row, relations)
			if err != nil {
				return struct{}{}, err
			}
			results = append(results, summary)
		}
		return struct{}{}, nil
	})
	if err != nil {
		return nil, err
	}
	return &shippinglistv1.ListShippingListsResponse{
		Results: results,
		Pagination: &typesv1.PaginationResponse{
			NumberOfResults: uint32(len(results)),
			CurrentPage:     currentPage,
			TotalPage:       totalPage,
			TotalCount:      uint32(totalCount),
		},
	}, nil
}
