package handlers

import (
	"context"

	taskv1 "github.com/anchoranger/harbour/gen/harbour/task/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (s *TaskHandler) AppendTaskLog(ctx context.Context, request *taskv1.AppendTaskLogRequest) (*taskv1.AppendTaskLogResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	response, err := s.service.AppendTaskLog(ctx, userContext.TenantId, userContext.UserId, request)
	if err != nil {
		return nil, taskServiceError(err)
	}
	return response, nil
}
