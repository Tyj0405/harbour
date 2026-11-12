package handlers

import (
	"context"
	"strings"

	incidentv1 "github.com/anchoranger/harbour/gen/harbour/incident/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/application/incident/services"
	"github.com/anchoranger/harbour/internal/ctx/claims"
	"github.com/anchoranger/harbour/internal/infrastructure/auth"
)

func (s *IncidentHandler) ListIncidents(ctx context.Context, req *incidentv1.ListIncidentsRequest) (*incidentv1.ListIncidentsResponse, error) {
	if !claims.IsAuthenticated(ctx, auth.AuthenticationStateRefresh) {
		return nil, common.ErrUnauthenticated
	}
	userClaims, _ := claims.FromContext(ctx)

	var pageSize uint32
	var offset uint64
	if pagination := req.GetPagination(); pagination != nil {
		pageSize = pagination.GetPageSize()
		offset = pagination.GetOffset()
	}

	result, err := s.service.ListIncidents(ctx, userClaims.TenantId, services.ListIncidentsParams{
		PortIDs:          req.GetPortId(),
		LatestStatuses:   req.GetLatestStatus(),
		Query:            strings.TrimSpace(req.GetQuery()),
		CreatedByUserIDs: req.GetCreatedByUserId(),
		PageSize:         pageSize,
		Offset:           offset,
	})
	if err != nil {
		return nil, incidentServiceError(err)
	}

	return &incidentv1.ListIncidentsResponse{
		Results: result.Results,
		Pagination: &typesv1.PaginationResponse{
			TotalCount: result.TotalCount,
		},
	}, nil
}
