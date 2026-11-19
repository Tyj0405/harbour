package handlers

import (
	"context"

	shippinglistv1 "github.com/anchoranger/harbour/gen/harbour/shipping/list/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (s *ShippingListHandler) GetShippingListFormOptions(ctx context.Context, _ *shippinglistv1.GetShippingListFormOptionsRequest) (*shippinglistv1.GetShippingListFormOptionsResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}
	response, err := s.service.GetShippingListFormOptions(ctx, userContext.TenantId)
	if err != nil {
		return nil, shippingServiceError(err)
	}
	return response, nil
}
