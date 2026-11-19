package handlers

import (
	"context"

	containerv1 "github.com/anchoranger/harbour/gen/harbour/container/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (s *ContainerHandler) ListContainers(ctx context.Context, request *containerv1.ListContainersRequest) (*containerv1.ListContainersResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}
	response, err := s.service.ListContainers(ctx, userContext.TenantId, request)
	if err != nil {
		return nil, containerServiceError(err)
	}
	return response, nil
}
