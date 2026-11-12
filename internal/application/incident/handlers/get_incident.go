package handlers

import (
	"context"

	incidentv1 "github.com/anchoranger/harbour/gen/harbour/incident/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/ctx/claims"
	"github.com/anchoranger/harbour/internal/infrastructure/auth"
)

func (s *IncidentHandler) GetIncident(ctx context.Context, req *incidentv1.GetIncidentRequest) (*incidentv1.GetIncidentResponse, error) {
	if !claims.IsAuthenticated(ctx, auth.AuthenticationStateRefresh) {
		return nil, common.ErrUnauthenticated
	}
	userClaims, _ := claims.FromContext(ctx)

	details, err := s.service.GetIncident(ctx, userClaims.TenantId, req.GetId())
	if err != nil {
		return nil, incidentServiceError(err)
	}
	return &incidentv1.GetIncidentResponse{Details: details}, nil
}
