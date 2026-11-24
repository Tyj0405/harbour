package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	incidentv1 "github.com/anchoranger/harbour/gen/harbour/incident/v1"
)

func (s *IncidentService) DeleteIncident(ctx context.Context, tenantID int64, request *incidentv1.DeleteIncidentRequest) (*incidentv1.DeleteIncidentResponse, error) {
	rows, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (int64, error) {
		return models.New(tx).DeleteIncident(ctx, request.Id)
	})
	if err != nil {
		return nil, fmt.Errorf("delete incident: %w", err)
	}
	if rows == 0 {
		return nil, ErrIncidentNotFound
	}
	return &incidentv1.DeleteIncidentResponse{}, nil
}
