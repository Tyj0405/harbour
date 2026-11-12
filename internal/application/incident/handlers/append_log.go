package handlers

import (
	"context"
	"strings"

	"connectrpc.com/connect/v2"

	incidentv1 "github.com/anchoranger/harbour/gen/harbour/incident/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/application/incident/services"
	"github.com/anchoranger/harbour/internal/ctx/claims"
	"github.com/anchoranger/harbour/internal/infrastructure/auth"
)

func (s *IncidentHandler) AppendIncidentLog(ctx context.Context, req *incidentv1.AppendIncidentLogRequest) (*incidentv1.AppendIncidentLogResponse, error) {
	if !claims.IsAuthenticated(ctx, auth.AuthenticationStateFull) {
		return nil, common.ErrUnauthenticated
	}
	userClaims, _ := claims.FromContext(ctx)

	if req == nil || req.GetId() <= 0 {
		return nil, connect.NewError(connect.CodeInvalidArgument, "id must be greater than zero")
	}
	if req.Info == nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, "info is required")
	}
	info := req.Info
	description := strings.TrimSpace(info.Description)
	if description == "" {
		return nil, connect.NewError(connect.CodeInvalidArgument, "description is required")
	}
	if info.Status == typesv1.IncidentStatus_INCIDENT_STATUS_UNSPECIFIED {
		return nil, connect.NewError(connect.CodeInvalidArgument, services.ErrInvalidStatus.Error())
	}

	createdID, err := s.service.AppendIncidentLog(ctx, userClaims.TenantId, userClaims.UserId, services.AppendIncidentLogParams{
		IncidentID:  req.GetId(),
		Status:      info.Status,
		Description: description,
		Remarks:     normalizedOptionalText(info.Remarks),
		Images:      normalizedImages(info.Images),
	})
	if err != nil {
		return nil, incidentServiceError(err)
	}
	return &incidentv1.AppendIncidentLogResponse{CreatedId: createdID}, nil
}
