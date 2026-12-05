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
	createdID, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (int64, error) {
		queries := models.New(tx)

		recipients, err := resolveRecipients(ctx, queries, request.GetRecipients(), request.GetAllUsers())
		if err != nil {
			return 0, err
		}

		notificationID, err := queries.CreateNotification(ctx, &models.CreateNotificationParams{
			Title:     request.GetTitle(),
			Content:   request.GetContent(),
			CreatedBy: createdBy,
		})
		if err != nil {
			return 0, fmt.Errorf("create notification: %w", err)
		}

		userIDs := make([]int64, 0, len(recipients))
		important := make([]bool, 0, len(recipients))
		for _, recipient := range recipients {
			userIDs = append(userIDs, recipient.userID)
			important = append(important, recipient.isImportant)
		}
		if err := queries.CreateNotificationDispatches(ctx, &models.CreateNotificationDispatchesParams{
			NotificationID: notificationID, UserIds: userIDs, ImportantFlags: important,
		}); err != nil {
			return 0, fmt.Errorf("create notification dispatch: %w", err)
		}

		return notificationID, nil
	})
	if err != nil {
		return nil, err
	}
	return &notificationv1.CreateNotificationResponse{CreatedId: createdID}, nil
}
