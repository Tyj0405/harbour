package handlers

import (
	"context"

	containerv1 "github.com/anchoranger/harbour/gen/harbour/container/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (s *ContainerHandler) UpdateContainer(ctx context.Context, request *containerv1.UpdateContainerRequest) (*containerv1.UpdateContainerResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	if !userContext.CanAction(typesv1.ResourcePolicy_RESOURCE_POLICY_EDIT_CONTAINER) {
		return nil, common.ErrUnauthorized
	}

	response, err := s.service.UpdateContainer(ctx, userContext.TenantId, request)
	if err != nil {
		return nil, containerServiceError(err)
	}
	return response, nil
}
