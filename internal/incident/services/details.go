package services

import (
	"context"
	"errors"
	"fmt"

	dbsqlc "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	commonv1 "github.com/anchoranger/harbour/gen/harbour/common/v1"
	incidentv1 "github.com/anchoranger/harbour/gen/harbour/incident/v1"
	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (s *IncidentService) GetIncident(ctx context.Context, incidentID int64) (*incidentv1.IncidentDetails, error) {
	queries := dbsqlc.New(s.Db)

	incidentRow, err := queries.GetIncidentSummary(ctx, incidentID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrIncidentNotFound
	}
	if err != nil {
		return nil, fmt.Errorf(
			"get incident summary: %w",
			err,
		)
	}
	logRows, err := queries.ListIncidentLogs(
		ctx,
		incidentID,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"list incident logs: %w",
			err,
		)
	}

	imageRows, err := queries.ListIncidentLogImages(
		ctx,
		incidentID,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"list incident log images: %w",
			err,
		)
	}
	imagesByLogID :=
		make(map[int64][]*incidentv1.IncidentLogImage)

	for _, imageRow := range imageRows {
		image := &incidentv1.IncidentLogImage{
			File: &commonv1.FileReference{
				Id:       imageRow.FileID,
				Filename: imageRow.Filename,
				Url:      imageRow.Url,
				Mimetype: imageRow.Mimetype,
				SizeKb:   imageRow.SizeKb,
			},
			Remarks: imageRow.Remarks,
		}

		imagesByLogID[imageRow.IncidentLogID] = append(
			imagesByLogID[imageRow.IncidentLogID],
			image,
		)
	}

	latestStatus :=
		incidentv1.IncidentStatus_INCIDENT_STATUS_UNSPECIFIED

	protoLogs :=
		make([]*incidentv1.IncidentLog, 0, len(logRows))

	for index, logRow := range logRows {
		status, err := incidentDetailsStatusFromDatabase(
			logRow.Status,
		)
		if err != nil {
			return nil, err
		}
		if index == 0 {
			latestStatus = status
		}

		createdAt := timestamppb.New(
			logRow.CreatedAt,
		)
		if err := createdAt.CheckValid(); err != nil {
			return nil, fmt.Errorf(
				"incident log %d has invalid created time: %w",
				logRow.ID,
				err,
			)
		}

		images := imagesByLogID[logRow.ID]
		if images == nil {
			images =
				make([]*incidentv1.IncidentLogImage, 0)
		}

		protoLog := &incidentv1.IncidentLog{
			Id:          logRow.ID,
			Status:      status,
			Description: logRow.Description,
			Remarks:     logRow.Remarks,
			CreatedAt:   createdAt,
			Images:      images,
			CreatedBy: &commonv1.UserReference{
				Id:       logRow.CreatedBy,
				Username: logRow.CreatedByUsername,
			},
		}

		protoLogs = append(protoLogs, protoLog)
	}

	incidentCreatedAt := timestamppb.New(
		incidentRow.CreatedAt,
	)
	if err := incidentCreatedAt.CheckValid(); err != nil {
		return nil, fmt.Errorf(
			"incident %d has invalid created time: %w",
			incidentRow.ID,
			err,
		)
	}

	protoIncident := &incidentv1.Incident{
		Id:          incidentRow.ID,
		Description: incidentRow.Description,

		Port: &commonv1.LocationReference{
			Id:   incidentRow.PortID,
			Name: incidentRow.PortName,
		},

		CreatedBy: &commonv1.UserReference{
			Id:       incidentRow.CreatedBy,
			Username: incidentRow.CreatedByUsername,
		},

		CreatedAt: incidentCreatedAt,

		LatestStatus: latestStatus,

		EvidenceCount: uint32(len(imageRows)),
	}

	if incidentRow.BerthID != nil &&
		incidentRow.BerthName != nil {

		protoIncident.SpecificLocation =
			&incidentv1.Incident_Berth{
				Berth: &commonv1.LocationReference{
					Id:   *incidentRow.BerthID,
					Name: *incidentRow.BerthName,
				},
			}

	} else if incidentRow.WharfID != nil &&
		incidentRow.WharfName != nil {

		protoIncident.SpecificLocation =
			&incidentv1.Incident_Wharf{
				Wharf: &commonv1.LocationReference{
					Id:   *incidentRow.WharfID,
					Name: *incidentRow.WharfName,
				},
			}

	} else if incidentRow.TerminalID != nil &&
		incidentRow.TerminalName != nil {

		protoIncident.SpecificLocation =
			&incidentv1.Incident_Terminal{
				Terminal: &commonv1.LocationReference{
					Id:   *incidentRow.TerminalID,
					Name: *incidentRow.TerminalName,
				},
			}
	}

	return &incidentv1.IncidentDetails{
		Incident: protoIncident,
		Logs:     protoLogs,
	}, nil
}

//func (s *IncidentService) GetIncident(ctx context.Context, incidentID int64) (*incidentv1.IncidentDetails, error) {
//	queries := dbsqlc.New(s.Db)
//	incident, err := queries.GetIncidentSummary(ctx, incidentID)
//	if err != nil {
//		return nil, err
//	}
//	logs, err := queries.GetIncidentLog(ctx, incidentID)
//	if err != nil {
//		return nil, err
//	}
//
//	return incidentv1.IncidentDetails{
//		Incident: incidentv1.Incident{
//			Id:          incident.Incident.ID,
//			Description: incident.Incident.Description,
//			Port: commonv1.LocationReference{
//				Id:   incident.Port.ID,
//				Name: incident.Port.Name,
//			},
//			SpecificLocation: nil,
//			CreatedBy: commonv1.UserReference{
//				Id:       incident.User.ID,
//				Username: incident.User.Username,
//			},
//			CreatedAt:incident.Incident.CreatedAt,
//			LatestStatus:  0,
//			EvidenceCount: ,
//		},nil
//	}
//
//}

func getIncidentDetails(ctx context.Context, db Database, incidentID int64) (*incidentv1.IncidentDetails, error) {
	return (&IncidentService{Db: db}).GetIncident(ctx, incidentID)
}

func incidentDetailsStatusFromDatabase(status dbsqlc.IncidentStatus) (incidentv1.IncidentStatus, error) {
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
