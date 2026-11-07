package handlers

import (
	"context"
	"errors"

	"connectrpc.com/connect"
	incidentv1 "github.com/anchoranger/harbour/gen/harbour/incident/v1"
)

func (s *ServiceHandler) GetIncident(ctx context.Context, req *incidentv1.GetIncidentRequest) (*incidentv1.GetIncidentResponse, error) {
	if s.session.GetLoginContext(ctx) == nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("login is required"))
	}
	if req == nil || req.IncidentId <= 0 {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("incident_id must be greater than zero"))
	}

	details, err := s.incidentService.GetIncident(ctx, req.IncidentId)
	if err != nil {
		return nil, incidentServiceError(err)
	}
	return &incidentv1.GetIncidentResponse{Details: details}, nil
}
