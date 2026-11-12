package services

import (
	"context"
	"fmt"
	"math"
	"strings"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	incidentv1 "github.com/anchoranger/harbour/gen/harbour/incident/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
	"github.com/anchoranger/harbour/internal/application/common"
)

type ListIncidentsParams struct {
	PortIDs          []int64
	LatestStatuses   []typesv1.IncidentStatus
	Query            string
	CreatedByUserIDs []int64
	PageSize         uint32
	Offset           uint64
}

type ListIncidentsResult struct {
	Results    []*incidentv1.IncidentSummary
	TotalCount uint64
}

type incidentListRows struct {
	rows       []*models.ListIncidentsRow
	totalCount int64
}

func (s *IncidentService) ListIncidents(ctx context.Context, tenantID int64, params ListIncidentsParams) (*ListIncidentsResult, error) {
	pageSize, err := common.NormalizePageSize(params.PageSize)
	if err != nil {
		return nil, err
	}
	offset, err := common.PageOffsetToInt64(params.Offset)
	if err != nil {
		return nil, err
	}

	databaseStatuses := make([]models.IncidentStatus, 0, len(params.LatestStatuses))
	for _, status := range params.LatestStatuses {
		databaseStatus, err := incidentStatusToDatabase(status)
		if err != nil {
			return nil, err
		}
		databaseStatuses = append(databaseStatuses, databaseStatus)
	}

	result, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (*incidentListRows, error) {
		queries := models.New(tx)
		searchQuery := strings.TrimSpace(params.Query)

		totalCount, err := queries.CountIncidents(ctx, &models.CountIncidentsParams{
			PortIds:          params.PortIDs,
			LatestStatuses:   databaseStatuses,
			CreatedByUserIds: params.CreatedByUserIDs,
			SearchQuery:      searchQuery,
		})
		if err != nil {
			return nil, fmt.Errorf("count incidents: %w", err)
		}

		rows, err := queries.ListIncidents(ctx, &models.ListIncidentsParams{
			PortIds:          params.PortIDs,
			LatestStatuses:   databaseStatuses,
			CreatedByUserIds: params.CreatedByUserIDs,
			SearchQuery:      searchQuery,
			ResultLimit:      int32(pageSize),
			ResultOffset:     offset,
		})
		if err != nil {
			return nil, err
		}
		return &incidentListRows{rows: rows, totalCount: totalCount}, nil
	})
	if err != nil {
		return nil, fmt.Errorf("list incidents: %w", err)
	}
	if result.totalCount < 0 {
		return nil, fmt.Errorf("incident list has an invalid total count")
	}

	results := make([]*incidentv1.IncidentSummary, 0, len(result.rows))
	for _, row := range result.rows {
		info, err := incidentFromRecord(incidentRecord{
			ID:                row.ID,
			Description:       row.Description,
			PortID:            row.PortID,
			PortName:          row.PortName,
			BerthID:           row.BerthID,
			BerthName:         row.BerthName,
			WharfID:           row.WharfID,
			WharfName:         row.WharfName,
			TerminalID:        row.TerminalID,
			TerminalName:      row.TerminalName,
			CreatedBy:         row.CreatedBy,
			CreatedByUsername: row.CreatedByUsername,
			CreatedAt:         row.CreatedAt,
		})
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

	return &ListIncidentsResult{Results: results, TotalCount: uint64(result.totalCount)}, nil
}
