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

func (s *IncidentService) GetIncident(ctx context.Context, tenantID int64, request *incidentv1.GetIncidentRequest) (*incidentv1.GetIncidentResponse, error) {
	var logs []*models.ListIncidentLogsRow
	var images []*models.ListIncidentLogImagesRow

	incident, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (*models.GetIncidentSummaryRow, error) {
		queries := models.New(tx)

		incident, err := queries.GetIncidentSummary(ctx, request.GetId())
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrIncidentNotFound
		}
		if err != nil {
			return nil, fmt.Errorf("get incident summary: %w", err)
		}

		logs, err = queries.ListIncidentLogs(ctx, request.GetId())
		if err != nil {
			return nil, fmt.Errorf("list incident logs: %w", err)
		}

		images, err = queries.ListIncidentLogImages(ctx, request.GetId())
		if err != nil {
			return nil, fmt.Errorf("list incident log images: %w", err)
		}

		return incident, nil
	})
	if err != nil {
		return nil, err
	}

	info, err := incidentFromSummaryRow(incident)
	if err != nil {
		return nil, err
	}

	imagesByLogID := make(map[int64][]*typesv1.ImageEvidenceReference)
	for _, imageRow := range images {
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

	incidentLogs := make([]*typesv1.IncidentLog, 0, len(logs))
	for _, logRow := range logs {
		status, err := incidentStatusFromDatabase(logRow.Status)
		if err != nil {
			return nil, err
		}
		createdAt := timestamppb.New(logRow.CreatedAt)
		if err := createdAt.CheckValid(); err != nil {
			return nil, fmt.Errorf("incident log %d has an invalid created time: %w", logRow.ID, err)
		}

		incidentLogs = append(incidentLogs, &typesv1.IncidentLog{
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

	return &incidentv1.GetIncidentResponse{
		Details: &incidentv1.IncidentDetails{Info: info, Logs: incidentLogs},
	}, nil
}
