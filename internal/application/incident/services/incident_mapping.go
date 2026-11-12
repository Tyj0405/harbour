package services

import (
	"fmt"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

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
