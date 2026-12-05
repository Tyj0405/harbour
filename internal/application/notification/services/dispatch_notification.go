package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	notificationv1 "github.com/anchoranger/harbour/gen/harbour/notification/v1"
)

func (s *NotificationService) DispatchNotification(
	ctx context.Context,
	tenantID int64,
	request *notificationv1.DispatchNotificationRequest,
) (*notificationv1.DispatchNotificationResponse, error) {
	return s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (*notificationv1.DispatchNotificationResponse, error) {
		queries := models.New(tx)

		_, err := queries.GetNotificationSummary(ctx, request.GetNotificationId())
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotificationNotFound
		}
		if err != nil {
			return nil, fmt.Errorf("get notification: %w", err)
		}

		recipients, err := resolveRecipients(ctx, queries, request.GetRecipients(), request.GetAllUsers())
		if err != nil {
			return nil, err
		}

		userIDs := make([]int64, 0, len(recipients))
		important := make([]bool, 0, len(recipients))
		for _, recipient := range recipients {
			userIDs = append(userIDs, recipient.userID)
			important = append(important, recipient.isImportant)
		}
		if err := queries.CreateNotificationDispatches(ctx, &models.CreateNotificationDispatchesParams{
			NotificationID: request.GetNotificationId(), UserIds: userIDs, ImportantFlags: important,
		}); err != nil {
			return nil, fmt.Errorf("create notification dispatch: %w", err)
		}

		return &notificationv1.DispatchNotificationResponse{}, nil
	})
}
