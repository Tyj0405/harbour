package handlers

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"connectrpc.com/connect"
	"github.com/alexedwards/scs/v2"
	commonv1 "github.com/anchoranger/harbour/gen/harbour/common/v1"
	incidentv1 "github.com/anchoranger/harbour/gen/harbour/incident/v1"
	"github.com/anchoranger/harbour/gen/harbour/incident/v1/incidentv1connect"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/incident/services"
)

type ServiceHandler struct {
	incidentv1connect.UnimplementedIncidentServiceHandler
	session         *auth.SessionManager
	incidentService *services.IncidentService
}

func NewServiceHandler(db services.Database, session *scs.SessionManager) *ServiceHandler {
	return &ServiceHandler{
		session:         &auth.SessionManager{Session: session},
		incidentService: &services.IncidentService{Db: db},
	}
}

func (s *ServiceHandler) ListIncidents(ctx context.Context, req *incidentv1.ListIncidentsRequest) (*incidentv1.ListIncidentsResponse, error) {
	if s.session.GetLoginContext(ctx) == nil {
		return nil, connect.NewError(connect.CodeUnauthenticated, errors.New("login is required"))
	}
	if req == nil || req.PortId <= 0 {
		return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("port_id must be greater than zero"))
	}

	query := ""
	if req.Query != nil {
		query = strings.TrimSpace(*req.Query)
		if utf8.RuneCountInString(query) > 200 {
			return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("query must not exceed 200 characters"))
		}
	}

	createdByUserID := int64(0)
	if req.CreatedByUserId != nil {
		if *req.CreatedByUserId <= 0 {
			return nil, connect.NewError(connect.CodeInvalidArgument, errors.New("created_by_user_id must be greater than zero"))
		}
		createdByUserID = *req.CreatedByUserId
	}

	pageSize := services.DefaultPageSize
	pageToken := ""
	if req.Pagination != nil {
		if req.Pagination.PageSize > services.MaxPageSize {
			return nil, connect.NewError(connect.CodeInvalidArgument, services.ErrInvalidPageSize)
		}
		if req.Pagination.PageSize > 0 {
			pageSize = req.Pagination.PageSize
		}
		if req.Pagination.PageToken != nil {
			pageToken = *req.Pagination.PageToken
		}
	}

	result, err := s.incidentService.ListIncidents(ctx, services.ListIncidentsParams{
		PortID:          req.PortId,
		LatestStatus:    req.LatestStatus,
		Query:           query,
		CreatedByUserID: createdByUserID,
		PageSize:        pageSize,
		PageToken:       pageToken,
	})
	if err != nil {
		switch {
		case errors.Is(err, services.ErrInvalidPageSize),
			errors.Is(err, services.ErrInvalidPageToken),
			errors.Is(err, services.ErrInvalidStatus):
			return nil, connect.NewError(connect.CodeInvalidArgument, err)
		default:
			return nil, connect.NewError(connect.CodeInternal, err)
		}
	}

	return &incidentv1.ListIncidentsResponse{
		Incidents: result.Incidents,
		Pagination: &commonv1.PaginationResponse{
			NextPageToken: result.NextPageToken,
		},
	}, nil
}
