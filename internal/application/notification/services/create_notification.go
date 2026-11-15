package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	notificationv1 "github.com/anchoranger/harbour/gen/harbour/notification/v1"
)

func (s *NotificationService) CreateNotification(
	ctx context.Context,
	tenantID int64,
	createdBy int64,
	request *notificationv1.CreateNotificationRequest,
) (*notificationv1.CreateNotificationResponse, error) {
	userIDs, err := recipientIDs(request.GetRecipients())
	if err != nil {
		return nil, err
	}

	createdID, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (int64, error) {
		queries := models.New(tx)

		existingUsers, err := queries.CountExistingUsers(ctx, userIDs)
		if err != nil {
			return 0, fmt.Errorf("check notification recipients: %w", err)
		}
		if existingUsers != int64(len(userIDs)) {
			return 0, ErrRecipientNotFound
		}

		notificationID, err := queries.CreateNotification(ctx, &models.CreateNotificationParams{
			Title:     request.GetTitle(),
			Content:   request.GetContent(),
			CreatedBy: createdBy,
		})
		if err != nil {
			return 0, fmt.Errorf("create notification: %w", err)
		}

		for _, recipient := range request.GetRecipients() {
			if err := queries.CreateNotificationDispatch(ctx, &models.CreateNotificationDispatchParams{
				NotificationID: notificationID,
				UserID:         recipient.GetUserId(),
				IsImportant:    recipient.GetIsImportant(),
			}); err != nil {
				return 0, fmt.Errorf("create notification dispatch: %w", err)
			}
		}
		return notificationID, nil
	})
	if err != nil {
		return nil, err
	}
	return &notificationv1.CreateNotificationResponse{CreatedId: createdID}, nil
}
