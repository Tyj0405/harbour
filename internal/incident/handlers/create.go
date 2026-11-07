package handlers

import (
	"context"
	"errors"
	"strings"

	"connectrpc.com/connect"
	incidentv1 "github.com/anchoranger/harbour/gen/harbour/incident/v1"
	"github.com/anchoranger/harbour/internal/incident/services"
)

func (s *ServiceHandler) CreateIncident(ctx context.Context, req *incidentv1.CreateIncidentRequest) (*incidentv1.CreateIncidentResponse, error) {
	authContext := s.session.GetLoginContext(ctx)
	if authContext == nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("login is required"))
	}
	if req == nil || req.PortId <= 0 {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("port_id must be greater than zero"))
	}
	description := strings.TrimSpace(req.Description)
	if description == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("description is required"))
	}

	params := services.CreateIncidentParams{
		Description: description,
		PortID:      req.PortId,
		CreatedBy:   authContext.UserID,
		Images:      normalizedImages(req.Images),
	}
	switch location := req.SpecificLocationId.(type) {
	case nil:
	case *incidentv1.CreateIncidentRequest_BerthId:
		if location.BerthId <= 0 {
			return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("berth_id must be greater than zero"))
		}
		params.BerthID = &location.BerthId
	case *incidentv1.CreateIncidentRequest_WharfId:
		if location.WharfId <= 0 {
			return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("wharf_id must be greater than zero"))
		}
		params.WharfID = &location.WharfId
	case *incidentv1.CreateIncidentRequest_TerminalId:
		if location.TerminalId <= 0 {
			return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("terminal_id must be greater than zero"))
		}
		params.TerminalID = &location.TerminalId
	default:
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("unsupported incident location"))
	}

	details, err := s.incidentService.CreateIncident(ctx, params)
	if err != nil {
		return nil, incidentServiceError(err)
	}
	return &incidentv1.CreateIncidentResponse{Details: details}, nil
}
