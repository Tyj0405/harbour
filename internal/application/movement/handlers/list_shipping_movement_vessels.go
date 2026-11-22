package handlers

import (
	"context"

	shippingmovementv1 "github.com/anchoranger/harbour/gen/harbour/shipping/movement/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (s *ShippingMovementHandler) ListShippingMovementVessels(ctx context.Context, _ *shippingmovementv1.ListShippingMovementVesselsRequest) (*shippingmovementv1.ListShippingMovementVesselsResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}
	response, err := s.service.ListShippingMovementVessels(ctx, userContext.TenantId)
	if err != nil {
		return nil, movementServiceError(err)
	}
	return response, nil
}
