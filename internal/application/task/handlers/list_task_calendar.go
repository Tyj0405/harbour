package handlers

import (
	"context"

	taskv1 "github.com/anchoranger/harbour/gen/harbour/task/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/ctx/claims"
	"github.com/anchoranger/harbour/internal/infrastructure/auth"
)

func (s *TaskHandler) ListTaskCalendar(ctx context.Context, request *taskv1.ListTaskCalendarRequest) (*taskv1.ListTaskCalendarResponse, error) {
	if !claims.IsAuthenticated(ctx, auth.AuthenticationStateRefresh) {
		return nil, common.ErrUnauthenticated
	}
	userClaims, _ := claims.FromContext(ctx)

	response, err := s.service.ListTaskCalendar(ctx, userClaims.TenantId, request)
	if err != nil {
		return nil, taskServiceError(err)
	}
	return response, nil
}
