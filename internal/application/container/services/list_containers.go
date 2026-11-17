package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	containerv1 "github.com/anchoranger/harbour/gen/harbour/container/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func (s *ContainerService) ListContainers(ctx context.Context, tenantID int64, request *containerv1.ListContainersRequest) (*containerv1.ListContainersResponse, error) {
	currentPage := request.Pagination.Page
	pageSize := request.Pagination.PageSize

	var (
		totalCount int64
		totalPage  uint32
		results    []*containerv1.CargoContainerSummary
	)
	_, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (struct{}, error) {
		queries := models.New(tx)
		filters := &models.CountContainersParams{
			SizeIds:     request.GetSizeId(),
			CargoIds:    request.GetCargoId(),
			SearchQuery: request.GetQuery(),
		}
		var err error
		totalCount, err = queries.CountContainers(ctx, filters)
		if err != nil {
			return struct{}{}, fmt.Errorf("count containers: %w", err)
		}
		if totalCount > 0 {
			totalPage = uint32((uint64(totalCount) + uint64(pageSize) - 1) / uint64(pageSize))
			currentPage = min(currentPage, totalPage)
		}

		rows, err := queries.ListContainers(ctx, &models.ListContainersParams{
			SizeIds:      filters.SizeIds,
			CargoIds:     filters.CargoIds,
			SearchQuery:  filters.SearchQuery,
			ResultLimit:  int32(pageSize),
			ResultOffset: int64(uint64(currentPage-1) * uint64(pageSize)),
		})
		if err != nil {
			return struct{}{}, fmt.Errorf("list containers: %w", err)
		}
		containerIDs := make([]int64, 0, len(rows))
		for _, row := range rows {
			containerIDs = append(containerIDs, row.ID)
		}
		cargoRows, err := queries.ListContainerCargoReferencesBatch(ctx, containerIDs)
		if err != nil {
			return struct{}{}, fmt.Errorf("list container cargos: %w", err)
		}
		cargosByContainer := make(map[int64][]*typesv1.CargoReference, len(rows))
		for _, cargo := range cargoRows {
			cargosByContainer[cargo.ContainerID] = append(
				cargosByContainer[cargo.ContainerID],
				&typesv1.CargoReference{Id: cargo.CargoID, Name: cargo.CargoName},
			)
		}

		results = make([]*containerv1.CargoContainerSummary, 0, len(rows))
		for _, row := range rows {
			results = append(results, &containerv1.CargoContainerSummary{
				Info:   containerFromListRow(row),
				Cargos: cargosByContainer[row.ID],
			})
		}
		return struct{}{}, nil
	})
	if err != nil {
		return nil, err
	}

	return &containerv1.ListContainersResponse{
		Results: results,
		Pagination: &typesv1.PaginationResponse{
			NumberOfResults: uint32(len(results)),
			CurrentPage:     currentPage,
			TotalPage:       totalPage,
			TotalCount:      uint32(totalCount),
		},
	}, nil
}
