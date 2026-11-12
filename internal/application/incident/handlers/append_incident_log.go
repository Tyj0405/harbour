package handlers

import (
	"context"

	incidentv1 "github.com/anchoranger/harbour/gen/harbour/incident/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/ctx/claims"
	"github.com/anchoranger/harbour/internal/infrastructure/auth"
)

func (s *IncidentHandler) AppendIncidentLog(ctx context.Context, req *incidentv1.AppendIncidentLogRequest) (*incidentv1.AppendIncidentLogResponse, error) {
	if !claims.IsAuthenticated(ctx, auth.AuthenticationStateRefresh) {
		return nil, common.ErrUnauthenticated
	}
	userClaims, _ := claims.FromContext(ctx)

	response, err := s.service.AppendIncidentLog(ctx, userClaims.TenantId, userClaims.UserId, req)
	if err != nil {
		return nil, incidentServiceError(err)
	}
	return response, nil
}
