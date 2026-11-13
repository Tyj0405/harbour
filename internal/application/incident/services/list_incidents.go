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
	databaseStatuses := make([]models.IncidentStatus, 0, len(request.GetLatestStatus()))
	for _, status := range request.GetLatestStatus() {
		databaseStatus, err := incidentStatusToDatabase(status)
		if err != nil {
			return nil, err
		}
		databaseStatuses = append(databaseStatuses, databaseStatus)
	}

	currentPage := request.Pagination.Page
	var (
		totalCount int64
		totalPage  uint32
	)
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

		totalPage = uint32(totalCount-1)/request.Pagination.PageSize + 1
		currentPage = min(currentPage, totalPage)

		return queries.ListIncidents(ctx, &models.ListIncidentsParams{
			PortIds:          request.GetPortId(),
			LatestStatuses:   databaseStatuses,
			CreatedByUserIds: request.GetCreatedByUserId(),
			SearchQuery:      request.GetQuery(),
			ResultLimit:      int32(request.Pagination.PageSize),
			ResultOffset:     int64((currentPage - 1) * request.Pagination.PageSize),
		})
	})
	if err != nil {
		return nil, fmt.Errorf("list incidents: %w", err)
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
			TotalPage:       totalPage,
			TotalCount:      uint32(totalCount),
		},
	}, nil
}
