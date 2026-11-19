package handlers

import (
	"context"

	taskv1 "github.com/anchoranger/harbour/gen/harbour/task/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (s *TaskHandler) ListTaskCalendar(ctx context.Context, request *taskv1.ListTaskCalendarRequest) (*taskv1.ListTaskCalendarResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	response, err := s.service.ListTaskCalendar(ctx, userContext.TenantId, request)
	if err != nil {
		return nil, taskServiceError(err)
	}
	return response, nil
}
