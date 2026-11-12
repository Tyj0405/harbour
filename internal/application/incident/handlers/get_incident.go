package handlers

import (
	"context"

	incidentv1 "github.com/anchoranger/harbour/gen/harbour/incident/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (s *IncidentHandler) GetIncident(ctx context.Context, req *incidentv1.GetIncidentRequest) (*incidentv1.GetIncidentResponse, error) {
	var userContext auth.UserAuthenticationContext
	if userContext, ok := user.FromContext(ctx); !ok || !userContext.IsAuthenticated(auth.AuthenticationStateRefresh) {
		return nil, common.ErrUnauthenticated
	}

	response, err := s.service.GetIncident(ctx, userContext.TenantId, req)
	if err != nil {
		return nil, incidentServiceError(err)
	}
	return response, nil
}
