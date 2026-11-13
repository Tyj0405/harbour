package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	taskv1 "github.com/anchoranger/harbour/gen/harbour/task/v1"
)

func (s *TaskService) ListTaskCalendar(ctx context.Context, tenantID int64, request *taskv1.ListTaskCalendarRequest) (*taskv1.ListTaskCalendarResponse, error) {
	filter := request.GetFilter()
	if filter == nil || filter.GetRangeStart() == nil || filter.GetRangeEnd() == nil {
		return nil, ErrInvalidCalendarRange
	}
	rangeStart := filter.GetRangeStart().AsTime()
	rangeEnd := filter.GetRangeEnd().AsTime()
	if !rangeStart.Before(rangeEnd) {
		return nil, ErrInvalidCalendarRange
	}

	databaseStatuses := make([]models.TaskStatus, 0, len(filter.GetLatestStatus()))
	for _, status := range filter.GetLatestStatus() {
		databaseStatus, err := taskStatusToDatabase(status)
		if err != nil {
			return nil, err
		}
		databaseStatuses = append(databaseStatuses, databaseStatus)
	}

	rows, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) ([]*models.ListTaskCalendarRow, error) {
		return models.New(tx).ListTaskCalendar(ctx, &models.ListTaskCalendarParams{
			RangeEnd:        rangeEnd,
			RangeStart:      rangeStart,
			PortIds:         filter.GetPortId(),
			LatestStatuses:  databaseStatuses,
			AssignedUserIds: filter.GetAssignedUserId(),
			SearchQuery:     filter.GetQuery(),
		})
	})
	if err != nil {
		return nil, fmt.Errorf("list task calendar: %w", err)
	}

	results := make([]*taskv1.TaskSummary, 0, len(rows))
	for _, row := range rows {
		info, err := taskFromCalendarRow(row)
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

	return &taskv1.ListTaskCalendarResponse{Results: results}, nil
}
