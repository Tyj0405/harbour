package handlers

import (
	"context"

	notificationv1 "github.com/anchoranger/harbour/gen/harbour/notification/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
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

	if !userContext.CanAction(typesv1.ResourcePolicy_RESOURCE_POLICY_CREATE_NOTIFICATION) {
		return nil, common.ErrUnauthorized
	}

	response, err := s.service.CreateNotification(ctx, userContext.TenantId, userContext.UserId, request)
	if err != nil {
		return nil, notificationServiceError(err)
	}
	return response, nil
}
