package handlers

import (
	"context"

	shippinglistv1 "github.com/anchoranger/harbour/gen/harbour/shipping/list/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (s *ShippingListHandler) RemoveShippingListItemImage(ctx context.Context, request *shippinglistv1.RemoveShippingListItemImageRequest) (*shippinglistv1.RemoveShippingListItemImageResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	if !userContext.CanAction(typesv1.ResourcePolicy_RESOURCE_POLICY_EDIT_SHIPPING_LIST) {
		return nil, common.ErrUnauthorized
	}

	response, err := s.service.RemoveShippingListItemImage(ctx, userContext.TenantId, request)
	if err != nil {
		return nil, shippingServiceError(err)
	}
	return response, nil
}
