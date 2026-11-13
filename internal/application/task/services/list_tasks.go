package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	taskv1 "github.com/anchoranger/harbour/gen/harbour/task/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
	"github.com/anchoranger/harbour/internal/application/common"
)

func (s *TaskService) ListTasks(ctx context.Context, tenantID int64, request *taskv1.ListTasksRequest) (*taskv1.ListTasksResponse, error) {
	var requestedPage uint32
	var requestedPageSize uint32
	if pagination := request.GetPagination(); pagination != nil {
		requestedPage = pagination.GetPage()
		requestedPageSize = pagination.GetPageSize()
	}

	currentPage, pageSize, offset, err := common.NormalizePagination(requestedPage, requestedPageSize)
	if err != nil {
		return nil, err
	}

	databaseStatuses := make([]models.TaskStatus, 0, len(request.GetLatestStatus()))
	for _, status := range request.GetLatestStatus() {
		databaseStatus, err := taskStatusToDatabase(status)
		if err != nil {
			return nil, err
		}
		databaseStatuses = append(databaseStatuses, databaseStatus)
	}

	var totalCount int64
	rows, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) ([]*models.ListTasksRow, error) {
		queries := models.New(tx)

		var err error
		totalCount, err = queries.CountTasks(ctx, &models.CountTasksParams{
			PortIds:         request.GetPortId(),
			LatestStatuses:  databaseStatuses,
			AssignedUserIds: request.GetAssignedUserId(),
			SearchQuery:     request.GetQuery(),
		})
		if err != nil {
			return nil, fmt.Errorf("count tasks: %w", err)
		}

		return queries.ListTasks(ctx, &models.ListTasksParams{
			PortIds:         request.GetPortId(),
			LatestStatuses:  databaseStatuses,
			AssignedUserIds: request.GetAssignedUserId(),
			SearchQuery:     request.GetQuery(),
			ResultLimit:     int32(pageSize),
			ResultOffset:    offset,
		})
	})
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	totalPages, responseTotalCount, err := common.PaginationTotals(totalCount, pageSize)
	if err != nil {
		return nil, err
	}

	results := make([]*taskv1.TaskSummary, 0, len(rows))
	for _, row := range rows {
		info, err := taskFromListRow(row)
		if err != nil {
			return nil, err
		}
		latestStatus, err := taskStatusFromDatabase(row.LatestStatus)
		if err != nil {
			return nil, err
		}

		results = append(results, &taskv1.TaskSummary{
			Info:         info,
			LatestStatus: latestStatus,
		})
	}

	return &taskv1.ListTasksResponse{
		Results: results,
		Pagination: &typesv1.PaginationResponse{
			NumberOfResults: uint32(len(results)),
			CurrentPage:     currentPage,
			TotalPage:       totalPages,
			TotalCount:      responseTotalCount,
		},
	}, nil
}
