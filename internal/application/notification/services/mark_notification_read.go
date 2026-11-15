package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	notificationv1 "github.com/anchoranger/harbour/gen/harbour/notification/v1"
)

func (s *NotificationService) MarkNotificationRead(
	ctx context.Context,
	tenantID int64,
	userID int64,
	request *notificationv1.MarkNotificationReadRequest,
) (*notificationv1.MarkNotificationReadResponse, error) {
	_, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (int64, error) {
		id, err := models.New(tx).MarkNotificationRead(ctx, &models.MarkNotificationReadParams{
			NotificationID: request.GetNotificationId(),
			UserID:         userID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, ErrNotificationNotFound
		}
		if err != nil {
			return 0, fmt.Errorf("mark notification read: %w", err)
		}
		return id, nil
	})
	if err != nil {
		return nil, err
	}
	return &notificationv1.MarkNotificationReadResponse{}, nil
}
