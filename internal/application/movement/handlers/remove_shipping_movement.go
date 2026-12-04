package handlers

import (
	"context"

	shippingmovementv1 "github.com/anchoranger/harbour/gen/harbour/shipping/movement/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (s *ShippingMovementHandler) RemoveShippingMovement(ctx context.Context, request *shippingmovementv1.RemoveShippingMovementRequest) (*shippingmovementv1.RemoveShippingMovementResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	if !userContext.CanAction(typesv1.ResourcePolicy_RESOURCE_POLICY_DELETE_SHIPPING_MOVEMENT) {
		return nil, common.ErrUnauthorized
	}

	response, err := s.service.RemoveShippingMovement(ctx, userContext.TenantId, request)
	if err != nil {
		return nil, movementServiceError(err)
	}
	return response, nil
}
