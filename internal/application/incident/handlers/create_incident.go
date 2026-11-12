package handlers

import (
	"context"
	"strings"

	incidentv1 "github.com/anchoranger/harbour/gen/harbour/incident/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/application/incident/services"
	"github.com/anchoranger/harbour/internal/ctx/claims"
	"github.com/anchoranger/harbour/internal/infrastructure/auth"
)

func (s *IncidentHandler) CreateIncident(ctx context.Context, req *incidentv1.CreateIncidentRequest) (*incidentv1.CreateIncidentResponse, error) {
	if !claims.IsAuthenticated(ctx, auth.AuthenticationStateRefresh) {
		return nil, common.ErrUnauthenticated
	}
	userClaims, _ := claims.FromContext(ctx)
	info := req.GetInfo()

	params := services.CreateIncidentParams{
		Description: strings.TrimSpace(info.GetDescription()),
		PortID:      info.GetPortId(),
		Images:      normalizedImages(info.GetImages()),
	}
	switch location := info.GetSpecificLocationId().(type) {
	case *incidentv1.CreateIncident_BerthId:
		params.BerthID = &location.BerthId
	case *incidentv1.CreateIncident_WharfId:
		params.WharfID = &location.WharfId
	case *incidentv1.CreateIncident_TerminalId:
		params.TerminalID = &location.TerminalId
	}

	createdID, err := s.service.CreateIncident(ctx, userClaims.TenantId, userClaims.UserId, params)
	if err != nil {
		return nil, incidentServiceError(err)
	}
	return &incidentv1.CreateIncidentResponse{CreatedId: createdID}, nil
}
