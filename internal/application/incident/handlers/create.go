package handlers

import (
	"context"
	"strings"

	"connectrpc.com/connect/v2"

	incidentv1 "github.com/anchoranger/harbour/gen/harbour/incident/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/application/incident/services"
	"github.com/anchoranger/harbour/internal/ctx/claims"
	"github.com/anchoranger/harbour/internal/infrastructure/auth"
)

func (s *IncidentHandler) CreateIncident(ctx context.Context, req *incidentv1.CreateIncidentRequest) (*incidentv1.CreateIncidentResponse, error) {
	if !claims.IsAuthenticated(ctx, auth.AuthenticationStateFull) {
		return nil, common.ErrUnauthenticated
	}
	userClaims, _ := claims.FromContext(ctx)

	if req == nil || req.Info == nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, "info is required")
	}
	info := req.Info
	description := strings.TrimSpace(info.Description)
	if description == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, "description is required")
	}
	if info.PortId <= 0 {
		return nil, connect.NewError(connect.CodeInvalidArgument, "port_id must be greater than zero")
	}

	params := services.CreateIncidentParams{
		Description: description,
		PortID:      info.PortId,
		Images:      normalizedImages(info.Images),
	}
	switch location := info.SpecificLocationId.(type) {
	case nil:
	case *incidentv1.CreateIncident_BerthId:
		if location.BerthId <= 0 {
			return nil, connect.NewError(connect.CodeInvalidArgument, "berth_id must be greater than zero")
		}
		params.BerthID = &location.BerthId
	case *incidentv1.CreateIncident_WharfId:
		if location.WharfId <= 0 {
			return nil, connect.NewError(connect.CodeInvalidArgument, "wharf_id must be greater than zero")
		}
		params.WharfID = &location.WharfId
	case *incidentv1.CreateIncident_TerminalId:
		if location.TerminalId <= 0 {
			return nil, connect.NewError(connect.CodeInvalidArgument, "terminal_id must be greater than zero")
		}
		params.TerminalID = &location.TerminalId
	default:
		return nil, connect.NewError(connect.CodeInvalidArgument, "unsupported incident location")
	}

	createdID, err := s.service.CreateIncident(ctx, userClaims.TenantId, userClaims.UserId, params)
	if err != nil {
		return nil, incidentServiceError(err)
	}
	return &incidentv1.CreateIncidentResponse{CreatedId: createdID}, nil
}
