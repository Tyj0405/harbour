package report

import (
	"fmt"
	"strings"

	"google.golang.org/protobuf/types/known/timestamppb"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	incidentv1 "github.com/anchoranger/harbour/gen/harbour/incident/v1"
	reportv1 "github.com/anchoranger/harbour/gen/harbour/report/v1"
	movementv1 "github.com/anchoranger/harbour/gen/harbour/shipping/movement/v1"
	taskv1 "github.com/anchoranger/harbour/gen/harbour/task/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

type movementKey struct {
	movementType int32
	id           int64
}

func recordFromRow(row *models.ListOperationalRecordsRow, cargos map[movementKey][]*typesv1.CargoReference) (*reportv1.OperationalRecord, error) {
	created := timestamppb.New(row.CreatedAt)
	if err := created.CheckValid(); err != nil {
		return nil, err
	}
	record := &reportv1.OperationalRecord{OccurredAt: created}
	switch reportv1.OperationalRecordType(row.RecordType) {
	case reportv1.OperationalRecordType_OPERATIONAL_RECORD_TYPE_CARGO_MOVEMENT:
		record.Record = &reportv1.OperationalRecord_CargoMovement{CargoMovement: &movementv1.ShippingMovementSummary{
			ShippingMovement: &typesv1.ShippingMovement{
				Id: row.ID, ShippingLabelId: row.ID,
				MovementType: typesv1.ShippingMovementType(row.MovementType),
				Vessel:       &typesv1.VesselReference{Id: row.VesselID, Name: row.VesselName}, Remarks: row.Remarks, CreatedAt: created,
			},
			Items: cargos[movementKey{row.MovementType, row.ID}], EvidenceCount: uint32(row.EvidenceCount),
		}}
	case reportv1.OperationalRecordType_OPERATIONAL_RECORD_TYPE_TASK:
		status, ok := typesv1.TaskStatus_value["TASK_STATUS_"+strings.ToUpper(row.LatestStatus)]
		if !ok || row.EndAt == nil {
			return nil, fmt.Errorf("invalid task report data for %d", row.ID)
		}
		task := &typesv1.Task{
			Id: row.ID, Name: row.Name, Description: row.Description,
			AssignedUser: &typesv1.UserReference{Id: row.AssignedUserID, Username: row.AssignedUserUsername},
			Port:         &typesv1.LocationReference{Id: row.PortID, Name: row.PortName},
			CreatedBy:    &typesv1.UserReference{Id: row.CreatedBy, Username: row.CreatedByUsername},
			CreatedAt:    created, EndAt: timestamppb.New(*row.EndAt),
		}
		if row.StartAt != nil {
			task.StartAt = timestamppb.New(*row.StartAt)
		}
		record.Record = &reportv1.OperationalRecord_Task{Task: &taskv1.TaskSummary{Info: task, LatestStatus: typesv1.TaskStatus(status)}}
	case reportv1.OperationalRecordType_OPERATIONAL_RECORD_TYPE_INCIDENT:
		status, ok := typesv1.IncidentStatus_value["INCIDENT_STATUS_"+strings.ToUpper(row.LatestStatus)]
		if !ok {
			return nil, fmt.Errorf("invalid incident report status %q", row.LatestStatus)
		}
		incident := &typesv1.Incident{
			Id: row.ID, Description: row.Description,
			Port:      &typesv1.LocationReference{Id: row.PortID, Name: row.PortName},
			CreatedBy: &typesv1.UserReference{Id: row.CreatedBy, Username: row.CreatedByUsername}, CreatedAt: created,
		}
		switch {
		case row.BerthID != 0:
			incident.SpecificLocation = &typesv1.Incident_Berth{Berth: &typesv1.LocationReference{Id: row.BerthID, Name: row.BerthName}}
		case row.WharfID != 0:
			incident.SpecificLocation = &typesv1.Incident_Wharf{Wharf: &typesv1.LocationReference{Id: row.WharfID, Name: row.WharfName}}
		case row.TerminalID != 0:
			incident.SpecificLocation = &typesv1.Incident_Terminal{Terminal: &typesv1.LocationReference{Id: row.TerminalID, Name: row.TerminalName}}
		}
		record.Record = &reportv1.OperationalRecord_Incident{Incident: &incidentv1.IncidentSummary{Info: incident, LatestStatus: typesv1.IncidentStatus(status), EvidenceCount: uint32(row.EvidenceCount)}}
	default:
		return nil, fmt.Errorf("unknown report record type %d", row.RecordType)
	}
	return record, nil
}
