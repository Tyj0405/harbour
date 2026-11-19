package handlers

import (
	"context"

	incidentv1 "github.com/anchoranger/harbour/gen/harbour/incident/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (s *IncidentHandler) UpdateIncident(ctx context.Context, request *incidentv1.UpdateIncidentRequest) (*incidentv1.UpdateIncidentResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	response, err := s.service.UpdateIncident(ctx, userContext.TenantId, userContext.UserId, request)
	if err != nil {
		return nil, incidentServiceError(err)
	}
	return response, nil
}
