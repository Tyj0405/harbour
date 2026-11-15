package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/types/known/timestamppb"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	notificationv1 "github.com/anchoranger/harbour/gen/harbour/notification/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func (s *NotificationService) GetNotification(
	ctx context.Context,
	tenantID int64,
	request *notificationv1.GetNotificationRequest,
) (*notificationv1.GetNotificationResponse, error) {
	var dispatchRows []*models.ListNotificationDispatchesRow
	summary, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (*models.GetNotificationSummaryRow, error) {
		queries := models.New(tx)

		summary, err := queries.GetNotificationSummary(ctx, request.GetNotificationId())
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotificationNotFound
		}
		if err != nil {
			return nil, fmt.Errorf("get notification: %w", err)
		}

		dispatchRows, err = queries.ListNotificationDispatches(ctx, request.GetNotificationId())
		if err != nil {
			return nil, fmt.Errorf("list notification dispatches: %w", err)
		}
		return summary, nil
	})
	if err != nil {
		return nil, err
	}

	notification, err := notificationFromValues(summary.ID, summary.Title, summary.Content, summary.CreatedBy, summary.CreatedByUsername, summary.CreatedAt)
	if err != nil {
		return nil, err
	}

	dispatches := make([]*typesv1.NotificationDispatch, 0, len(dispatchRows))
	for _, row := range dispatchRows {
		sentAt := timestamppb.New(row.SentAt)
		if err := sentAt.CheckValid(); err != nil {
			return nil, fmt.Errorf("notification %d has an invalid sent time: %w", summary.ID, err)
		}
		readAt, err := optionalTimestamp(row.ReadAt)
		if err != nil {
			return nil, fmt.Errorf("notification %d has an invalid read time: %w", summary.ID, err)
		}

		dispatches = append(dispatches, &typesv1.NotificationDispatch{
			User: &typesv1.UserReference{
				Id:       row.UserID,
				Username: row.Username,
			},
			IsImportant: row.IsImportant,
			SentAt:      sentAt,
			ReadAt:      readAt,
		})
	}

	return &notificationv1.GetNotificationResponse{
		Details: &notificationv1.NotificationDetails{
			Notification: notification,
			Dispatches:   dispatches,
		},
	}, nil
}
