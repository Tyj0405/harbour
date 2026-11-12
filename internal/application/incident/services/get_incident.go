package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"google.golang.org/protobuf/types/known/timestamppb"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	incidentv1 "github.com/anchoranger/harbour/gen/harbour/incident/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

type incidentDetailsRows struct {
	incident *models.GetIncidentSummaryRow
	logs     []*models.ListIncidentLogsRow
	images   []*models.ListIncidentLogImagesRow
}

func (s *IncidentService) GetIncident(ctx context.Context, tenantID, incidentID int64) (*incidentv1.IncidentDetails, error) {
	rows, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (*incidentDetailsRows, error) {
		queries := models.New(tx)

		incident, err := queries.GetIncidentSummary(ctx, incidentID)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrIncidentNotFound
		}
		if err != nil {
			return nil, fmt.Errorf("get incident summary: %w", err)
		}

		logs, err := queries.ListIncidentLogs(ctx, incidentID)
		if err != nil {
			return nil, fmt.Errorf("list incident logs: %w", err)
		}

		images, err := queries.ListIncidentLogImages(ctx, incidentID)
		if err != nil {
			return nil, fmt.Errorf("list incident log images: %w", err)
		}

		return &incidentDetailsRows{incident: incident, logs: logs, images: images}, nil
	})
	if err != nil {
		return nil, err
	}

	info, err := incidentFromRecord(incidentRecord{
		ID:                rows.incident.ID,
		Description:       rows.incident.Description,
		PortID:            rows.incident.PortID,
		PortName:          rows.incident.PortName,
		BerthID:           rows.incident.BerthID,
		BerthName:         rows.incident.BerthName,
		WharfID:           rows.incident.WharfID,
		WharfName:         rows.incident.WharfName,
		TerminalID:        rows.incident.TerminalID,
		TerminalName:      rows.incident.TerminalName,
		CreatedBy:         rows.incident.CreatedBy,
		CreatedByUsername: rows.incident.CreatedByUsername,
		CreatedAt:         rows.incident.CreatedAt,
	})
	if err != nil {
		return nil, err
	}

	imagesByLogID := make(map[int64][]*typesv1.ImageEvidenceReference)
	for _, imageRow := range rows.images {
		imagesByLogID[imageRow.IncidentLogID] = append(imagesByLogID[imageRow.IncidentLogID], &typesv1.ImageEvidenceReference{
			File: &typesv1.FileReference{
				Id:       imageRow.FileID,
				Filename: imageRow.Filename,
				Url:      imageRow.Url,
				Mimetype: imageRow.Mimetype,
				SizeKb:   imageRow.SizeKb,
			},
			Remarks: imageRow.Remarks,
		})
	}

	logs := make([]*typesv1.IncidentLog, 0, len(rows.logs))
	for _, logRow := range rows.logs {
		status, err := incidentStatusFromDatabase(logRow.Status)
		if err != nil {
			return nil, err
		}
		createdAt := timestamppb.New(logRow.CreatedAt)
		if err := createdAt.CheckValid(); err != nil {
			return nil, fmt.Errorf("incident log %d has an invalid created time: %w", logRow.ID, err)
		}

		logs = append(logs, &typesv1.IncidentLog{
			Id:          logRow.ID,
			Status:      status,
			Description: logRow.Description,
			Remarks:     logRow.Remarks,
			CreatedAt:   createdAt,
			Images:      imagesByLogID[logRow.ID],
			CreatedBy: &typesv1.UserReference{
				Id:       logRow.CreatedBy,
				Username: logRow.CreatedByUsername,
			},
		})
	}

	return &incidentv1.IncidentDetails{Info: info, Logs: logs}, nil
}
