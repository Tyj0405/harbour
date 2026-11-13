package services

import (
	"context"
	"fmt"
	"math"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	incidentv1 "github.com/anchoranger/harbour/gen/harbour/incident/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
	"github.com/anchoranger/harbour/internal/application/common"
)

func (s *IncidentService) ListIncidents(ctx context.Context, tenantID int64, request *incidentv1.ListIncidentsRequest) (*incidentv1.ListIncidentsResponse, error) {
	var requestedPage uint32
	var requestedPageSize uint32
	if pagination := request.GetPagination(); pagination != nil {
		requestedPage = pagination.GetPage()
		requestedPageSize = pagination.GetPageSize()
	}

	currentPage, pageSize, offset, err := common.NormalizePagination(requestedPage, requestedPageSize)
	if err != nil {
		return nil, err
	}

	databaseStatuses := make([]models.IncidentStatus, 0, len(request.GetLatestStatus()))
	for _, status := range request.GetLatestStatus() {
		databaseStatus, err := incidentStatusToDatabase(status)
		if err != nil {
			return nil, err
		}
		databaseStatuses = append(databaseStatuses, databaseStatus)
	}

	var totalCount int64
	rows, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) ([]*models.ListIncidentsRow, error) {
		queries := models.New(tx)

		var err error
		totalCount, err = queries.CountIncidents(ctx, &models.CountIncidentsParams{
			PortIds:          request.GetPortId(),
			LatestStatuses:   databaseStatuses,
			CreatedByUserIds: request.GetCreatedByUserId(),
			SearchQuery:      request.GetQuery(),
		})
		if err != nil {
			return nil, fmt.Errorf("count incidents: %w", err)
		}

		return queries.ListIncidents(ctx, &models.ListIncidentsParams{
			PortIds:          request.GetPortId(),
			LatestStatuses:   databaseStatuses,
			CreatedByUserIds: request.GetCreatedByUserId(),
			SearchQuery:      request.GetQuery(),
			ResultLimit:      int32(pageSize),
			ResultOffset:     offset,
		})
	})
	if err != nil {
		return nil, fmt.Errorf("list incidents: %w", err)
	}
	totalPages, responseTotalCount, err := common.PaginationTotals(totalCount, pageSize)
	if err != nil {
		return nil, err
	}

	results := make([]*incidentv1.IncidentSummary, 0, len(rows))
	for _, row := range rows {
		info, err := incidentFromListRow(row)
		if err != nil {
			return nil, err
		}

		latestStatus, err := incidentStatusFromDatabase(row.LatestStatus)
		if err != nil {
			return nil, err
		}
		if row.EvidenceCount < 0 || row.EvidenceCount > math.MaxUint32 {
			return nil, fmt.Errorf("incident %d has an invalid evidence count", row.ID)
		}
		results = append(results, &incidentv1.IncidentSummary{
			Info:          info,
			LatestStatus:  latestStatus,
			EvidenceCount: uint32(row.EvidenceCount),
		})
	}

	return &incidentv1.ListIncidentsResponse{
		Results: results,
		Pagination: &typesv1.PaginationResponse{
			NumberOfResults: uint32(len(results)),
			CurrentPage:     currentPage,
			TotalPage:       totalPages,
			TotalCount:      responseTotalCount,
		},
	}, nil
}
