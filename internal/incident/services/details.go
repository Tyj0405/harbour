package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/anchoranger/harbour/gen/dbsqlc"
	commonv1 "github.com/anchoranger/harbour/gen/harbour/common/v1"
	incidentv1 "github.com/anchoranger/harbour/gen/harbour/incident/v1"
	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (s *IncidentService) GetIncident(ctx context.Context, incidentID int64) (*incidentv1.IncidentDetails, error) {
	queries := dbsqlc.New(s.Db)
	incident, err := queries.GetIncidentSummary(ctx, incidentID)
	if err != nil {
		return nil, err
	}
	logs, err := queries.GetIncidentLog(ctx, incidentID)
	if err != nil {
		return nil, err
	}

	return incidentv1.IncidentDetails{
		Incident: incidentv1.Incident{
			Id:          incident.Incident.ID,
			Description: incident.Incident.Description,
			Port: commonv1.LocationReference{
				Id:   incident.Port.ID,
				Name: incident.Port.Name,
			},
			SpecificLocation: nil,
			CreatedBy: commonv1.UserReference{
				Id:       incident.User.ID,
				Username: incident.User.Username,
			},
			CreatedAt:incident.Incident.CreatedAt,
			LatestStatus:  0,
			EvidenceCount: ,
		},nil
	}

}

func getIncidentDetails(ctx context.Context, db dbsqlc.DBTX, incidentID int64) (*incidentv1.IncidentDetails, error) {
	queries := dbsqlc.New(db)
	row, err := queries.GetIncident(ctx, incidentID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrIncidentNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get incident: %w", err)
	}

	incident, err := incidentFromGetRow(row)
	if err != nil {
		return nil, err
	}

	logRows, err := queries.ListIncidentLogs(ctx, incidentID)
	if err != nil {
		return nil, fmt.Errorf("list incident logs: %w", err)
	}
	imageRows, err := queries.ListIncidentLogImages(ctx, incidentID)
	if err != nil {
		return nil, fmt.Errorf("list incident log images: %w", err)
	}

	imagesByLogID := make(map[int64][]*incidentv1.IncidentLogImage)
	for _, imageRow := range imageRows {
		if imageRow.SizeKb < 0 {
			return nil, fmt.Errorf("file %d has an invalid size", imageRow.FileID)
		}
		imagesByLogID[imageRow.IncidentLogID] = append(
			imagesByLogID[imageRow.IncidentLogID],
			&incidentv1.IncidentLogImage{
				File: &commonv1.FileReference{
					Id:       imageRow.FileID,
					Filename: imageRow.Filename,
					Url:      imageRow.Url,
					Mimetype: imageRow.Mimetype,
					SizeKb:   imageRow.SizeKb,
				},
				Remarks: imageRow.Remarks,
			},
		)
	}

	logs := make([]*incidentv1.IncidentLog, 0, len(logRows))
	for _, logRow := range logRows {
		status, err := incidentStatusFromDatabase(logRow.Status)
		if err != nil {
			return nil, err
		}
		createdAt := timestamppb.New(logRow.CreatedAt)
		if err := createdAt.CheckValid(); err != nil {
			return nil, fmt.Errorf("incident log %d has an invalid created time: %w", logRow.ID, err)
		}

		images := imagesByLogID[logRow.ID]
		if images == nil {
			images = make([]*incidentv1.IncidentLogImage, 0)
		}
		logs = append(logs, &incidentv1.IncidentLog{
			Id:          logRow.ID,
			Status:      status,
			Description: logRow.Description,
			Remarks:     logRow.Remarks,
			CreatedAt:   createdAt,
			Images:      images,
		})
	}

	return &incidentv1.IncidentDetails{
		Incident: incident,
		Logs:     logs,
	}, nil
}

func incidentFromGetRow(row *dbsqlc.GetIncidentRow) (*incidentv1.Incident, error) {
	return incidentFromRow(&dbsqlc.ListIncidentsRow{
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
		LatestStatus:      row.LatestStatus,
		EvidenceCount:     row.EvidenceCount,
	})
}
