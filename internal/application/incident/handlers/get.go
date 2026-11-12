package handlers

import (
	"context"

	"connectrpc.com/connect/v2"

	incidentv1 "github.com/anchoranger/harbour/gen/harbour/incident/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/ctx/claims"
	"github.com/anchoranger/harbour/internal/infrastructure/auth"
)

func (s *IncidentHandler) GetIncident(ctx context.Context, req *incidentv1.GetIncidentRequest) (*incidentv1.GetIncidentResponse, error) {
	if !claims.IsAuthenticated(ctx, auth.AuthenticationStateFull) {
		return nil, common.ErrUnauthenticated
	}
	userClaims, _ := claims.FromContext(ctx)

	if req == nil || req.GetId() <= 0 {
		return nil, connect.NewError(connect.CodeInvalidArgument, "id must be greater than zero")
	}

	details, err := s.service.GetIncident(ctx, userClaims.TenantId, req.GetId())
	if err != nil {
		return nil, incidentServiceError(err)
	}
	return &incidentv1.GetIncidentResponse{Details: details}, nil
}
