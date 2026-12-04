package handlers

import (
	"context"

	taskv1 "github.com/anchoranger/harbour/gen/harbour/task/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (s *TaskHandler) AppendTaskLog(ctx context.Context, request *taskv1.AppendTaskLogRequest) (*taskv1.AppendTaskLogResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	if !userContext.CanAction(typesv1.ResourcePolicy_RESOURCE_POLICY_EDIT_TASK) {
		return nil, common.ErrUnauthorized
	}

	response, err := s.service.AppendTaskLog(ctx, userContext.TenantId, userContext.UserId, request)
	if err != nil {
		return nil, taskServiceError(err)
	}
	return response, nil
}
