package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	incidentv1 "github.com/anchoranger/harbour/gen/harbour/incident/v1"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (s *IncidentService) UpdateIncidentLog(ctx context.Context, tenantID int64, request *incidentv1.UpdateIncidentLogRequest) (*incidentv1.UpdateIncidentLogResponse, error) {
	info := request.GetInfo()
	status := models.IncidentStatusOpen
	if info.Status != nil {
		var err error
		status, err = incidentStatusToDatabase(info.GetStatus())
		if err != nil {
			return nil, err
		}
	}
	_, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (any, error) {
		queries := models.New(tx)
		if _, err := queries.GetIncidentLogForUpdate(ctx, request.Id); errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrIncidentLogNotFound
		} else if err != nil {
			return nil, fmt.Errorf("lock incident log: %w", err)
		}
		if err := queries.UpdateIncidentLog(ctx, &models.UpdateIncidentLogParams{
			LogID: request.Id, UpdateStatus: info.Status != nil, Status: status,
			Description: info.Description, UpdateRemarks: info.Remarks != nil, Remarks: info.GetRemarks(),
		}); err != nil {
			return nil, fmt.Errorf("update incident log: %w", err)
		}
		if info.ImageReplacement != nil {
			if err := queries.RemoveIncidentLogImages(ctx, request.Id); err != nil {
				return nil, err
			}
			// One bulk insert; a failed attachment rolls back the entire edit.
			images, err := json.Marshal(info.ImageReplacement.Items)
			if err != nil {
				return nil, err
			}
			if len(info.ImageReplacement.Items) > 0 {
				if err := queries.CreateIncidentLogImages(ctx, &models.CreateIncidentLogImagesParams{LogID: request.Id, Images: images}); err != nil {
					var constraint *pgconn.PgError
					if errors.As(err, &constraint) {
						if constraint.Code == "23503" {
							return nil, ErrInvalidFile
						}
						if constraint.Code == "23505" {
							return nil, ErrDuplicateFile
						}
					}
					return nil, fmt.Errorf("replace incident log attachments: %w", err)
				}
			}
		}
		return nil, nil
	})
	if err != nil {
		return nil, err
	}
	return &incidentv1.UpdateIncidentLogResponse{}, nil
}
