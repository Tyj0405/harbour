package handlers

import (
	"context"
	"strings"
	"unicode/utf8"

	"connectrpc.com/connect/v2"
	"github.com/uptrace/opentelemetry-go-extra/otelzap"

	incidentv1 "github.com/anchoranger/harbour/gen/harbour/incident/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/application/incident/services"
	"github.com/anchoranger/harbour/internal/ctx/claims"
	"github.com/anchoranger/harbour/internal/infrastructure/auth"
	"github.com/anchoranger/harbour/internal/infrastructure/database"
)

type IncidentHandler struct {
	logger  *otelzap.Logger
	service *services.IncidentService
}

func NewHandler(pool *database.Pool, logger *otelzap.Logger) *IncidentHandler {
	return &IncidentHandler{logger: logger, service: services.NewService(pool)}
}

func (s *IncidentHandler) ListIncidents(ctx context.Context, req *incidentv1.ListIncidentsRequest) (*incidentv1.ListIncidentsResponse, error) {
	if !claims.IsAuthenticated(ctx, auth.AuthenticationStateFull) {
		return nil, common.ErrUnauthenticated
	}
	userClaims, _ := claims.FromContext(ctx)

	if req == nil {
		return nil, connect.NewError(connect.CodeInvalidArgument, "request is required")
	}
	query := strings.TrimSpace(req.GetQuery())
	if utf8.RuneCountInString(query) > 200 {
		return nil, connect.NewError(connect.CodeInvalidArgument, "query must not exceed 200 characters")
	}
	if err := validatePositiveIDs("port_id", req.GetPortId()); err != nil {
		return nil, err
	}
	if err := validatePositiveIDs("created_by_user_id", req.GetCreatedByUserId()); err != nil {
		return nil, err
	}
	for _, status := range req.GetLatestStatus() {
		if status == typesv1.IncidentStatus_INCIDENT_STATUS_UNSPECIFIED {
			return nil, connect.NewError(connect.CodeInvalidArgument, services.ErrInvalidStatus.Error())
		}
	}

	pageSize := services.DefaultPageSize
	pageToken := ""
	if req.Pagination != nil {
		if req.Pagination.PageSize > services.MaxPageSize {
			return nil, connect.NewError(connect.CodeInvalidArgument, services.ErrInvalidPageSize.Error())
		}
		if req.Pagination.PageSize > 0 {
			pageSize = req.Pagination.PageSize
		}
		pageToken = req.Pagination.GetPageToken()
	}

	result, err := s.service.ListIncidents(ctx, userClaims.TenantId, services.ListIncidentsParams{
		PortIDs:          req.GetPortId(),
		LatestStatuses:   req.GetLatestStatus(),
		Query:            query,
		CreatedByUserIDs: req.GetCreatedByUserId(),
		PageSize:         pageSize,
		PageToken:        pageToken,
	})
	if err != nil {
		return nil, incidentServiceError(err)
	}

	return &incidentv1.ListIncidentsResponse{
		Results: result.Results,
		Pagination: &typesv1.PaginationResponse{
			NextPageToken: result.NextPageToken,
		},
	}, nil
}

func validatePositiveIDs(field string, ids []int64) error {
	for _, id := range ids {
		if id <= 0 {
			return connect.NewError(connect.CodeInvalidArgument, field+" must be greater than zero")
		}
	}
	return nil
}
