package handlers

import (
	"context"

	incidentv1 "github.com/anchoranger/harbour/gen/harbour/incident/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
)

func (s *IncidentHandler) UpdateIncidentLog(ctx context.Context, request *incidentv1.UpdateIncidentLogRequest) (*incidentv1.UpdateIncidentLogResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	if !userContext.CanAction(typesv1.ResourcePolicy_RESOURCE_POLICY_EDIT_INCIDENT_LOG) {
		return nil, common.ErrUnauthorized
	}

	response, err := s.service.UpdateIncidentLog(ctx, userContext.TenantId, request)
	if err != nil {
		return nil, incidentServiceError(err)
	}
	return response, nil
}
