package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	incidentv1 "github.com/anchoranger/harbour/gen/harbour/incident/v1"
	notificationservices "github.com/anchoranger/harbour/internal/application/notification/services"
)

func (s *IncidentService) AppendIncidentLog(ctx context.Context, tenantID, userID int64, request *incidentv1.AppendIncidentLogRequest) (*incidentv1.AppendIncidentLogResponse, error) {
	info := request.GetInfo()
	databaseStatus, err := incidentStatusToDatabase(info.GetStatus())
	if err != nil {
		return nil, err
	}

	createdID, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (int64, error) {
		queries := models.New(tx)

		incident, err := queries.GetIncidentSummary(ctx, request.GetId())
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, ErrIncidentNotFound
		} else if err != nil {
			return 0, fmt.Errorf("get incident before appending log: %w", err)
		}

		logID, err := queries.CreateIncidentLog(ctx, &models.CreateIncidentLogParams{
			IncidentID:  request.GetId(),
			Status:      databaseStatus,
			Description: info.GetDescription(),
			Remarks:     info.Remarks,
			CreatedBy:   userID,
		})
		if err != nil {
			return 0, fmt.Errorf("append incident log: %w", err)
		}

		for _, image := range info.Images {
			if err := queries.CreateIncidentLogImage(ctx, &models.CreateIncidentLogImageParams{
				IncidentLogID: logID,
				FileID:        image.FileId,
				Remarks:       image.Remarks,
			}); err != nil {
				return 0, fmt.Errorf("attach file %d to incident log: %w", image.FileId, err)
			}
		}

		if err := notificationservices.CreateAutomaticNotification(
			ctx,
			queries,
			userID,
			fmt.Sprintf("Incident INC-%d updated", incident.ID),
			"A new status update was added to an incident you reported.",
			incident.CreatedBy,
		); err != nil {
			return 0, err
		}

		return logID, nil
	})
	if err != nil {
		return nil, err
	}
	return &incidentv1.AppendIncidentLogResponse{CreatedId: createdID}, nil
}
