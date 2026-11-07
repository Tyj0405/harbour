package handlers

import (
	"context"
	"errors"
	"strings"

	"connectrpc.com/connect"
	incidentv1 "github.com/anchoranger/harbour/gen/harbour/incident/v1"
	"github.com/anchoranger/harbour/internal/incident/services"
)

func (s *ServiceHandler) AppendIncidentLog(ctx context.Context, req *incidentv1.AppendIncidentLogRequest) (*incidentv1.AppendIncidentLogResponse, error) {
	if s.session.GetLoginContext(ctx) == nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("login is required"))
	}
	if req == nil || req.IncidentId <= 0 {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("incident_id must be greater than zero"))
	}
	description := strings.TrimSpace(req.Description)
	if description == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("description is required"))
	}

	result, err := s.incidentService.AppendIncidentLog(ctx, services.AppendIncidentLogParams{
		IncidentID:  req.IncidentId,
		Status:      req.Status,
		Description: description,
		Remarks:     normalizedOptionalText(req.Remarks),
		Images:      normalizedImages(req.Images),
	})
	if err != nil {
		return nil, incidentServiceError(err)
	}
	return &incidentv1.AppendIncidentLogResponse{
		Log:          result.Log,
		LatestStatus: result.LatestStatus,
	}, nil
}
