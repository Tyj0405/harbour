package handlers

import (
	"context"

	notificationv1 "github.com/anchoranger/harbour/gen/harbour/notification/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (s *AdminNotificationHandler) CreateNotification(
	ctx context.Context,
	request *notificationv1.CreateNotificationRequest,
) (*notificationv1.CreateNotificationResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	response, err := s.service.CreateNotification(ctx, userContext.TenantId, userContext.UserId, request)
	if err != nil {
		return nil, notificationServiceError(err)
	}
	return response, nil
}
