package handlers

import (
	"context"

	shippinglistv1 "github.com/anchoranger/harbour/gen/harbour/shipping/list/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (s *ShippingListHandler) RemoveShippingListItem(ctx context.Context, request *shippinglistv1.RemoveShippingListItemRequest) (*shippinglistv1.RemoveShippingListItemResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}
	response, err := s.service.RemoveShippingListItem(ctx, userContext.TenantId, request)
	if err != nil {
		return nil, shippingServiceError(err)
	}
	return response, nil
}
