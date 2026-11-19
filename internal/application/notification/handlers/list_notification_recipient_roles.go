package handlers

import (
	"context"

	notificationv1 "github.com/anchoranger/harbour/gen/harbour/notification/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (s *AdminNotificationHandler) ListNotificationRecipientRoles(
	ctx context.Context,
	_ *notificationv1.ListNotificationRecipientRolesRequest,
) (*notificationv1.ListNotificationRecipientRolesResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	response, err := s.service.ListNotificationRecipientRoles(ctx, userContext.TenantId)
	if err != nil {
		return nil, notificationServiceError(err)
	}
	return response, nil
}
