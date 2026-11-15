package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	notificationv1 "github.com/anchoranger/harbour/gen/harbour/notification/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func (s *NotificationService) ListNotifications(
	ctx context.Context,
	tenantID int64,
	request *notificationv1.ListNotificationsRequest,
) (*notificationv1.ListNotificationsResponse, error) {
	currentPage := request.Pagination.Page
	pageSize := request.Pagination.PageSize

	var (
		totalCount int64
		totalPage  uint32
	)
	rows, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) ([]*models.ListNotificationsRow, error) {
		queries := models.New(tx)

		var err error
		totalCount, err = queries.CountNotifications(ctx, &models.CountNotificationsParams{
			SearchQuery:      request.GetQuery(),
			CreatedByUserIds: request.GetCreatedByUserId(),
		})
		if err != nil {
			return nil, fmt.Errorf("count notifications: %w", err)
		}
		if totalCount > 0 {
			totalPage = uint32((uint64(totalCount) + uint64(pageSize) - 1) / uint64(pageSize))
			currentPage = min(currentPage, totalPage)
		}

		return queries.ListNotifications(ctx, &models.ListNotificationsParams{
			SearchQuery:      request.GetQuery(),
			CreatedByUserIds: request.GetCreatedByUserId(),
			ResultLimit:      int32(pageSize),
			ResultOffset:     int64(uint64(currentPage-1) * uint64(pageSize)),
		})
	})
	if err != nil {
		return nil, fmt.Errorf("list notifications: %w", err)
	}

	results := make([]*notificationv1.NotificationSummary, 0, len(rows))
	for _, row := range rows {
		notification, err := notificationFromValues(row.ID, row.Title, row.Content, row.CreatedBy, row.CreatedByUsername, row.CreatedAt)
		if err != nil {
			return nil, err
		}
		results = append(results, &notificationv1.NotificationSummary{
			Notification:   notification,
			RecipientCount: uint32(row.RecipientCount),
			ReadCount:      uint32(row.ReadCount),
		})
	}

	return &notificationv1.ListNotificationsResponse{
		Notifications: results,
		Pagination: &typesv1.PaginationResponse{
			NumberOfResults: uint32(len(results)),
			CurrentPage:     currentPage,
			TotalPage:       totalPage,
			TotalCount:      uint32(totalCount),
		},
	}, nil
}
