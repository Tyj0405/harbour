package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	notificationv1 "github.com/anchoranger/harbour/gen/harbour/notification/v1"
)

func (s *NotificationService) ListNotificationRecipientRoles(
	ctx context.Context,
	tenantID int64,
) (*notificationv1.ListNotificationRecipientRolesResponse, error) {
	roles, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) ([]*notificationv1.NotificationRecipientRole, error) {
		rows, err := models.New(tx).ListNotificationRecipientRoles(ctx)
		if err != nil {
			return nil, fmt.Errorf("list notification recipient roles: %w", err)
		}

		result := make([]*notificationv1.NotificationRecipientRole, 0, len(rows))
		for _, row := range rows {
			result = append(result, &notificationv1.NotificationRecipientRole{
				Id:        row.ID,
				Name:      row.Name,
				UserCount: uint32(row.UserCount),
			})
		}
		return result, nil
	})
	if err != nil {
		return nil, err
	}
	return &notificationv1.ListNotificationRecipientRolesResponse{Roles: roles}, nil
}
