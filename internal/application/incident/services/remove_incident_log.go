package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	incidentv1 "github.com/anchoranger/harbour/gen/harbour/incident/v1"
)

func (s *IncidentService) RemoveIncidentLog(ctx context.Context, tenantID int64, request *incidentv1.RemoveIncidentLogRequest) (*incidentv1.RemoveIncidentLogResponse, error) {
	_, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (any, error) {
		queries := models.New(tx)
		incidentID, err := queries.GetIncidentLogForUpdate(ctx, request.Id)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrIncidentLogNotFound
		}
		if err != nil {
			return nil, fmt.Errorf("lock incident log: %w", err)
		}
		count, err := queries.CountIncidentLogs(ctx, incidentID)
		if err != nil {
			return nil, fmt.Errorf("count incident logs: %w", err)
		}
		if count <= 1 {
			return nil, ErrLastIncidentLog
		}
		if err := queries.RemoveIncidentLogImages(ctx, request.Id); err != nil {
			return nil, fmt.Errorf("remove log attachments: %w", err)
		}
		return nil, queries.RemoveIncidentLog(ctx, request.Id)
	})
	if err != nil {
		return nil, err
	}
	return &incidentv1.RemoveIncidentLogResponse{}, nil
}
