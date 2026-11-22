package handlers

import (
	"context"

	shippingmovementv1 "github.com/anchoranger/harbour/gen/harbour/shipping/movement/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (s *ShippingMovementHandler) RemoveShippingMovementItemImage(ctx context.Context, request *shippingmovementv1.RemoveShippingMovementItemImageRequest) (*shippingmovementv1.RemoveShippingMovementItemImageResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}
	response, err := s.service.RemoveShippingMovementItemImage(ctx, userContext.TenantId, request)
	if err != nil {
		return nil, movementServiceError(err)
	}
	return response, nil
}
