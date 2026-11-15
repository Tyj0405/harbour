package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/types/known/timestamppb"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	notificationv1 "github.com/anchoranger/harbour/gen/harbour/notification/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func (s *NotificationService) ListMyNotifications(
	ctx context.Context,
	tenantID int64,
	userID int64,
	request *notificationv1.ListMyNotificationsRequest,
) (*notificationv1.ListMyNotificationsResponse, error) {
	currentPage := request.Pagination.Page
	pageSize := request.Pagination.PageSize

	var (
		totalCount int64
		totalPage  uint32
	)
	rows, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) ([]*models.ListMyNotificationsRow, error) {
		queries := models.New(tx)

		var err error
		totalCount, err = queries.CountMyNotifications(ctx, &models.CountMyNotificationsParams{
			UserID:          userID,
			ReadFilter:      request.Read,
			ImportantFilter: request.IsImportant,
		})
		if err != nil {
			return nil, fmt.Errorf("count my notifications: %w", err)
		}
		if totalCount > 0 {
			totalPage = uint32((uint64(totalCount) + uint64(pageSize) - 1) / uint64(pageSize))
			currentPage = min(currentPage, totalPage)
		}

		return queries.ListMyNotifications(ctx, &models.ListMyNotificationsParams{
			UserID:          userID,
			ReadFilter:      request.Read,
			ImportantFilter: request.IsImportant,
			ResultLimit:     int32(pageSize),
			ResultOffset:    int64(uint64(currentPage-1) * uint64(pageSize)),
		})
	})
	if err != nil {
		return nil, fmt.Errorf("list my notifications: %w", err)
	}

	results := make([]*typesv1.UserNotification, 0, len(rows))
	for _, row := range rows {
		notification, err := notificationFromValues(row.ID, row.Title, row.Content, row.CreatedBy, row.CreatedByUsername, row.CreatedAt)
		if err != nil {
			return nil, err
		}

		sentAt := timestamppb.New(row.SentAt)
		if err := sentAt.CheckValid(); err != nil {
			return nil, fmt.Errorf("notification %d has an invalid sent time: %w", row.ID, err)
		}
		readAt, err := optionalTimestamp(row.ReadAt)
		if err != nil {
			return nil, fmt.Errorf("notification %d has an invalid read time: %w", row.ID, err)
		}

		results = append(results, &typesv1.UserNotification{
			Notification: notification,
			IsImportant:  row.IsImportant,
			SentAt:       sentAt,
			ReadAt:       readAt,
		})
	}

	return &notificationv1.ListMyNotificationsResponse{
		Results: results,
		Pagination: &typesv1.PaginationResponse{
			NumberOfResults: uint32(len(results)),
			CurrentPage:     currentPage,
			TotalPage:       totalPage,
			TotalCount:      uint32(totalCount),
		},
	}, nil
}
