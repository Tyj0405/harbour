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

func (s *IncidentHandler) AppendIncidentLog(ctx context.Context, req *incidentv1.AppendIncidentLogRequest) (*incidentv1.AppendIncidentLogResponse, error) {
	if !claims.IsAuthenticated(ctx, auth.AuthenticationStateRefresh) {
		return nil, common.ErrUnauthenticated
	}
	userClaims, _ := claims.FromContext(ctx)
	info := req.GetInfo()

	createdID, err := s.service.AppendIncidentLog(ctx, userClaims.TenantId, userClaims.UserId, services.AppendIncidentLogParams{
		IncidentID:  req.GetId(),
		Status:      info.GetStatus(),
		Description: strings.TrimSpace(info.GetDescription()),
		Remarks:     normalizedOptionalText(info.Remarks),
		Images:      normalizedImages(info.GetImages()),
	})
	if err != nil {
		return nil, incidentServiceError(err)
	}
	return &incidentv1.AppendIncidentLogResponse{CreatedId: createdID}, nil
}
