package services

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/types/known/timestamppb"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	incidentv1 "github.com/anchoranger/harbour/gen/harbour/incident/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

const (
	DefaultPageSize uint32 = 20
	MaxPageSize     uint32 = 100
)

var (
	ErrInvalidPageSize  = errors.New("page size must be between 1 and 100")
	ErrInvalidPageToken = errors.New("invalid page token")
	ErrInvalidStatus    = errors.New("invalid incident status")
	ErrIncidentNotFound = errors.New("incident not found")
	ErrInvalidLocation  = errors.New("location does not belong to the selected port")
	ErrInvalidFile      = errors.New("attachment file does not exist")
	ErrDuplicateFile    = errors.New("the same attachment file was provided more than once")
)

type ListIncidentsParams struct {
	PortIDs          []int64
	LatestStatuses   []typesv1.IncidentStatus
	Query            string
	CreatedByUserIDs []int64
	PageSize         uint32
	PageToken        string
}

type ListIncidentsResult struct {
	Results       []*incidentv1.IncidentSummary
	NextPageToken *string
}

type incidentRecord struct {
	ID                int64
	Description       string
	PortID            int64
	PortName          string
	BerthID           *int64
	BerthName         *string
	WharfID           *int64
	WharfName         *string
	TerminalID        *int64
	TerminalName      *string
	CreatedBy         int64
	CreatedByUsername string
	CreatedAt         time.Time
}

// ListIncidents keeps the handler thin: it reads the filters, while this
// service selects the tenant schema, runs the query, and builds API values.
func (s *IncidentService) ListIncidents(ctx context.Context, tenantID int64, params ListIncidentsParams) (*ListIncidentsResult, error) {
	if params.PageSize == 0 {
		params.PageSize = DefaultPageSize
	}
	if params.PageSize > MaxPageSize {
		return nil, ErrInvalidPageSize
	}

	beforeID, err := decodePageToken(params.PageToken)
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

	rows, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) ([]*models.ListIncidentsRow, error) {
		queries := models.New(tx)
		return queries.ListIncidents(ctx, &models.ListIncidentsParams{
			PortIds:          params.PortIDs,
			LatestStatuses:   databaseStatuses,
			CreatedByUserIds: params.CreatedByUserIDs,
			SearchQuery:      strings.TrimSpace(params.Query),
			BeforeID:         beforeID,
			ResultLimit:      int32(params.PageSize) + 1,
		})
	})
	if err != nil {
		return nil, fmt.Errorf("list incidents: %w", err)
	}

	hasNextPage := len(rows) > int(params.PageSize)
	if hasNextPage {
		rows = rows[:params.PageSize]
	}

	results := make([]*incidentv1.IncidentSummary, 0, len(rows))
	for _, row := range rows {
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

	var nextPageToken *string
	if hasNextPage && len(rows) > 0 {
		token := encodePageToken(rows[len(rows)-1].ID)
		nextPageToken = &token
	}

	return &ListIncidentsResult{Results: results, NextPageToken: nextPageToken}, nil
}

func incidentFromRecord(record incidentRecord) (*typesv1.Incident, error) {
	createdAt := timestamppb.New(record.CreatedAt)
	if err := createdAt.CheckValid(); err != nil {
		return nil, fmt.Errorf("incident %d has an invalid created time: %w", record.ID, err)
	}

	incident := &typesv1.Incident{
		Id:          record.ID,
		Description: record.Description,
		Port: &typesv1.LocationReference{
			Id:   record.PortID,
			Name: record.PortName,
		},
		CreatedBy: &typesv1.UserReference{
			Id:       record.CreatedBy,
			Username: record.CreatedByUsername,
		},
		CreatedAt: createdAt,
	}

	specificLocationCount := 0
	if record.BerthID != nil {
		specificLocationCount++
		if record.BerthName == nil {
			return nil, fmt.Errorf("incident %d berth name is missing", record.ID)
		}
		incident.SpecificLocation = &typesv1.Incident_Berth{
			Berth: &typesv1.LocationReference{Id: *record.BerthID, Name: *record.BerthName},
		}
	}
	if record.WharfID != nil {
		specificLocationCount++
		if record.WharfName == nil {
			return nil, fmt.Errorf("incident %d wharf name is missing", record.ID)
		}
		incident.SpecificLocation = &typesv1.Incident_Wharf{
			Wharf: &typesv1.LocationReference{Id: *record.WharfID, Name: *record.WharfName},
		}
	}
	if record.TerminalID != nil {
		specificLocationCount++
		if record.TerminalName == nil {
			return nil, fmt.Errorf("incident %d terminal name is missing", record.ID)
		}
		incident.SpecificLocation = &typesv1.Incident_Terminal{
			Terminal: &typesv1.LocationReference{Id: *record.TerminalID, Name: *record.TerminalName},
		}
	}
	if specificLocationCount > 1 {
		return nil, fmt.Errorf("incident %d has more than one specific location", record.ID)
	}

	return incident, nil
}

func incidentStatusToDatabase(status typesv1.IncidentStatus) (models.IncidentStatus, error) {
	switch status {
	case typesv1.IncidentStatus_INCIDENT_STATUS_OPEN:
		return models.IncidentStatusOpen, nil
	case typesv1.IncidentStatus_INCIDENT_STATUS_INVESTIGATING:
		return models.IncidentStatusInvestigating, nil
	case typesv1.IncidentStatus_INCIDENT_STATUS_RESOLVING:
		return models.IncidentStatusResolving, nil
	case typesv1.IncidentStatus_INCIDENT_STATUS_RESOLVED:
		return models.IncidentStatusResolved, nil
	case typesv1.IncidentStatus_INCIDENT_STATUS_NOT_PLANNED:
		return models.IncidentStatusNotPlanned, nil
	default:
		return "", ErrInvalidStatus
	}
}

func incidentStatusFromDatabase(status models.IncidentStatus) (typesv1.IncidentStatus, error) {
	switch status {
	case models.IncidentStatusOpen:
		return typesv1.IncidentStatus_INCIDENT_STATUS_OPEN, nil
	case models.IncidentStatusInvestigating:
		return typesv1.IncidentStatus_INCIDENT_STATUS_INVESTIGATING, nil
	case models.IncidentStatusResolving:
		return typesv1.IncidentStatus_INCIDENT_STATUS_RESOLVING, nil
	case models.IncidentStatusResolved:
		return typesv1.IncidentStatus_INCIDENT_STATUS_RESOLVED, nil
	case models.IncidentStatusNotPlanned:
		return typesv1.IncidentStatus_INCIDENT_STATUS_NOT_PLANNED, nil
	default:
		return typesv1.IncidentStatus_INCIDENT_STATUS_UNSPECIFIED,
			fmt.Errorf("unknown database incident status %q", status)
	}
}

func encodePageToken(id int64) string {
	return base64.RawURLEncoding.EncodeToString([]byte(strconv.FormatInt(id, 10)))
}

func decodePageToken(token string) (int64, error) {
	if token == "" {
		return 0, nil
	}
	decoded, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return 0, ErrInvalidPageToken
	}
	id, err := strconv.ParseInt(string(decoded), 10, 64)
	if err != nil || id <= 0 {
		return 0, ErrInvalidPageToken
	}
	return id, nil
}
