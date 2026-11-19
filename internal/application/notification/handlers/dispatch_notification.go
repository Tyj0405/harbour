package handlers

import (
	"context"

	notificationv1 "github.com/anchoranger/harbour/gen/harbour/notification/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (s *AdminNotificationHandler) DispatchNotification(
	ctx context.Context,
	request *notificationv1.DispatchNotificationRequest,
) (*notificationv1.DispatchNotificationResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	response, err := s.service.DispatchNotification(ctx, userContext.TenantId, request)
	if err != nil {
		return nil, notificationServiceError(err)
	}
	return response, nil
}
