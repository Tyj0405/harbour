package services

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"strconv"

	"github.com/anchoranger/harbour/gen/dbsqlc"
	commonv1 "github.com/anchoranger/harbour/gen/harbour/common/v1"
	incidentv1 "github.com/anchoranger/harbour/gen/harbour/incident/v1"
	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/types/known/timestamppb"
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
	PortID          int64
	LatestStatus    *incidentv1.IncidentStatus
	Query           string
	CreatedByUserID int64
	PageSize        uint32
	PageToken       string
}

type ListIncidentsResult struct {
	Incidents     []*incidentv1.Incident
	NextPageToken *string
}

type Database interface {
	dbsqlc.DBTX
	Begin(context.Context) (pgx.Tx, error)
}

type IncidentService struct {
	Db Database
}

// ListIncidents returns one page of incidents. The status comes from the
// newest incident_log row rather than from the incidents table itself.
func (s *IncidentService) ListIncidents(ctx context.Context, params ListIncidentsParams) (*ListIncidentsResult, error) {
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

	filterStatus := params.LatestStatus != nil
	databaseStatus := dbsqlc.IncidentStatusOpen
	if filterStatus {
		databaseStatus, err = incidentStatusToDatabase(*params.LatestStatus)
		if err != nil {
			return nil, err
		}
	}

	rows, err := dbsqlc.New(s.Db).ListIncidents(ctx, &dbsqlc.ListIncidentsParams{
		PortID:          params.PortID,
		FilterStatus:    filterStatus,
		LatestStatus:    databaseStatus,
		SearchQuery:     params.Query,
		CreatedByUserID: params.CreatedByUserID,
		BeforeID:        beforeID,
		ResultLimit:     int32(params.PageSize) + 1,
	})
	if err != nil {
		return nil, fmt.Errorf("list incidents: %w", err)
	}

	hasNextPage := len(rows) > int(params.PageSize)
	if hasNextPage {
		rows = rows[:params.PageSize]
	}

	incidents := make([]*incidentv1.Incident, 0, len(rows))
	for _, row := range rows {
		incident, err := incidentFromRow(row)
		if err != nil {
			return nil, err
		}
		incidents = append(incidents, incident)
	}

	var nextPageToken *string
	if hasNextPage && len(rows) > 0 {
		token := encodePageToken(rows[len(rows)-1].ID)
		nextPageToken = &token
	}

	return &ListIncidentsResult{
		Incidents:     incidents,
		NextPageToken: nextPageToken,
	}, nil
}

func incidentFromRow(row *dbsqlc.ListIncidentsRow) (*incidentv1.Incident, error) {
	latestStatus, err := incidentStatusFromDatabase(row.LatestStatus)
	if err != nil {
		return nil, err
	}
	if row.EvidenceCount < 0 || row.EvidenceCount > math.MaxUint32 {
		return nil, fmt.Errorf("incident %d has an invalid evidence count", row.ID)
	}

	createdAt := timestamppb.New(row.CreatedAt)
	if err := createdAt.CheckValid(); err != nil {
		return nil, fmt.Errorf("incident %d has an invalid created time: %w", row.ID, err)
	}

	incident := &incidentv1.Incident{
		Id:          row.ID,
		Description: row.Description,
		Port: &commonv1.LocationReference{
			Id:   row.PortID,
			Name: row.PortName,
		},
		CreatedBy: &commonv1.UserReference{
			Id:       row.CreatedBy,
			Username: row.CreatedByUsername,
		},
		CreatedAt:     createdAt,
		LatestStatus:  latestStatus,
		EvidenceCount: uint32(row.EvidenceCount),
	}

	specificLocationCount := 0
	if row.BerthID != nil {
		specificLocationCount++
		if row.BerthName == nil {
			return nil, fmt.Errorf("incident %d berth name is missing", row.ID)
		}
		incident.SpecificLocation = &incidentv1.Incident_Berth{
			Berth: &commonv1.LocationReference{Id: *row.BerthID, Name: *row.BerthName},
		}
	}
	if row.WharfID != nil {
		specificLocationCount++
		if row.WharfName == nil {
			return nil, fmt.Errorf("incident %d wharf name is missing", row.ID)
		}
		incident.SpecificLocation = &incidentv1.Incident_Wharf{
			Wharf: &commonv1.LocationReference{Id: *row.WharfID, Name: *row.WharfName},
		}
	}
	if row.TerminalID != nil {
		specificLocationCount++
		if row.TerminalName == nil {
			return nil, fmt.Errorf("incident %d terminal name is missing", row.ID)
		}
		incident.SpecificLocation = &incidentv1.Incident_Terminal{
			Terminal: &commonv1.LocationReference{Id: *row.TerminalID, Name: *row.TerminalName},
		}
	}
	if specificLocationCount > 1 {
		return nil, fmt.Errorf("incident %d has more than one specific location", row.ID)
	}

	return incident, nil
}

func incidentStatusToDatabase(status incidentv1.IncidentStatus) (dbsqlc.IncidentStatus, error) {
	switch status {
	case incidentv1.IncidentStatus_INCIDENT_STATUS_OPEN:
		return dbsqlc.IncidentStatusOpen, nil
	case incidentv1.IncidentStatus_INCIDENT_STATUS_INVESTIGATING:
		return dbsqlc.IncidentStatusInvestigating, nil
	case incidentv1.IncidentStatus_INCIDENT_STATUS_RESOLVING:
		return dbsqlc.IncidentStatusResolving, nil
	case incidentv1.IncidentStatus_INCIDENT_STATUS_RESOLVED:
		return dbsqlc.IncidentStatusResolved, nil
	case incidentv1.IncidentStatus_INCIDENT_STATUS_NOT_PLANNED:
		return dbsqlc.IncidentStatusNotPlanned, nil
	default:
		return "", ErrInvalidStatus
	}
}

func incidentStatusFromDatabase(status dbsqlc.IncidentStatus) (incidentv1.IncidentStatus, error) {
	switch status {
	case dbsqlc.IncidentStatusOpen:
		return incidentv1.IncidentStatus_INCIDENT_STATUS_OPEN, nil
	case dbsqlc.IncidentStatusInvestigating:
		return incidentv1.IncidentStatus_INCIDENT_STATUS_INVESTIGATING, nil
	case dbsqlc.IncidentStatusResolving:
		return incidentv1.IncidentStatus_INCIDENT_STATUS_RESOLVING, nil
	case dbsqlc.IncidentStatusResolved:
		return incidentv1.IncidentStatus_INCIDENT_STATUS_RESOLVED, nil
	case dbsqlc.IncidentStatusNotPlanned:
		return incidentv1.IncidentStatus_INCIDENT_STATUS_NOT_PLANNED, nil
	default:
		return incidentv1.IncidentStatus_INCIDENT_STATUS_UNSPECIFIED,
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
