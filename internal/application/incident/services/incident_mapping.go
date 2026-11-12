package services

import (
	"fmt"

	"google.golang.org/protobuf/types/known/timestamppb"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func incidentFromListRow(row *models.ListIncidentsRow) (*typesv1.Incident, error) {
	createdAt := timestamppb.New(row.CreatedAt)
	if err := createdAt.CheckValid(); err != nil {
		return nil, fmt.Errorf("incident %d has an invalid created time: %w", row.ID, err)
	}

	incident := &typesv1.Incident{
		Id:          row.ID,
		Description: row.Description,
		Port: &typesv1.LocationReference{
			Id:   row.PortID,
			Name: row.PortName,
		},
		CreatedBy: &typesv1.UserReference{
			Id:       row.CreatedBy,
			Username: row.CreatedByUsername,
		},
		CreatedAt: createdAt,
	}

	if err := setSpecificLocation(incident, row.ID, row.BerthID, row.BerthName, row.WharfID, row.WharfName, row.TerminalID, row.TerminalName); err != nil {
		return nil, err
	}
	return incident, nil
}

func incidentFromSummaryRow(row *models.GetIncidentSummaryRow) (*typesv1.Incident, error) {
	createdAt := timestamppb.New(row.CreatedAt)
	if err := createdAt.CheckValid(); err != nil {
		return nil, fmt.Errorf("incident %d has an invalid created time: %w", row.ID, err)
	}

	incident := &typesv1.Incident{
		Id:          row.ID,
		Description: row.Description,
		Port: &typesv1.LocationReference{
			Id:   row.PortID,
			Name: row.PortName,
		},
		CreatedBy: &typesv1.UserReference{
			Id:       row.CreatedBy,
			Username: row.CreatedByUsername,
		},
		CreatedAt: createdAt,
	}

	if err := setSpecificLocation(incident, row.ID, row.BerthID, row.BerthName, row.WharfID, row.WharfName, row.TerminalID, row.TerminalName); err != nil {
		return nil, err
	}
	return incident, nil
}

func setSpecificLocation(
	incident *typesv1.Incident,
	incidentID int64,
	berthID *int64,
	berthName *string,
	wharfID *int64,
	wharfName *string,
	terminalID *int64,
	terminalName *string,
) error {
	specificLocationCount := 0
	if berthID != nil {
		specificLocationCount++
		if berthName == nil {
			return fmt.Errorf("incident %d berth name is missing", incidentID)
		}
		incident.SpecificLocation = &typesv1.Incident_Berth{
			Berth: &typesv1.LocationReference{Id: *berthID, Name: *berthName},
		}
	}
	if wharfID != nil {
		specificLocationCount++
		if wharfName == nil {
			return fmt.Errorf("incident %d wharf name is missing", incidentID)
		}
		incident.SpecificLocation = &typesv1.Incident_Wharf{
			Wharf: &typesv1.LocationReference{Id: *wharfID, Name: *wharfName},
		}
	}
	if terminalID != nil {
		specificLocationCount++
		if terminalName == nil {
			return fmt.Errorf("incident %d terminal name is missing", incidentID)
		}
		incident.SpecificLocation = &typesv1.Incident_Terminal{
			Terminal: &typesv1.LocationReference{Id: *terminalID, Name: *terminalName},
		}
	}
	if specificLocationCount > 1 {
		return fmt.Errorf("incident %d has more than one specific location", incidentID)
	}
	return nil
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
