package handlers

import (
	"context"

	incidentv1 "github.com/anchoranger/harbour/gen/harbour/incident/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (s *IncidentHandler) DeleteIncident(ctx context.Context, request *incidentv1.DeleteIncidentRequest) (*incidentv1.DeleteIncidentResponse, error) {
	caller, ok := user.FromContext(ctx)
	if !ok || !caller.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}
	response, err := s.service.DeleteIncident(ctx, caller.TenantId, request)
	if err != nil {
		return nil, incidentServiceError(err)
	}
	return response, nil
}
