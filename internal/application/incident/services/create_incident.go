package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

type CreateIncidentParams struct {
	Description string
	PortID      int64
	BerthID     *int64
	WharfID     *int64
	TerminalID  *int64
	Images      []*typesv1.ImageEvidenceAttachment
}

func (s *IncidentService) CreateIncident(ctx context.Context, tenantID, userID int64, params CreateIncidentParams) (int64, error) {
	if countSpecificLocations(params.BerthID, params.WharfID, params.TerminalID) > 1 {
		return 0, ErrInvalidLocation
	}

	createdID, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (int64, error) {
		queries := models.New(tx)

		belongsToPort, err := queries.IncidentLocationBelongsToPort(ctx, &models.IncidentLocationBelongsToPortParams{
			PortID:     params.PortID,
			BerthID:    params.BerthID,
			WharfID:    params.WharfID,
			TerminalID: params.TerminalID,
		})
		if err != nil {
			return 0, fmt.Errorf("validate incident location: %w", err)
		}
		if !belongsToPort {
			return 0, ErrInvalidLocation
		}
		if err := validateImageInputs(ctx, queries, params.Images); err != nil {
			return 0, err
		}

		incidentID, err := queries.CreateIncident(ctx, &models.CreateIncidentParams{
			Description: params.Description,
			BerthID:     params.BerthID,
			WharfID:     params.WharfID,
			TerminalID:  params.TerminalID,
			PortID:      params.PortID,
			CreatedBy:   userID,
		})
		if err != nil {
			return 0, fmt.Errorf("create incident: %w", err)
		}

		logID, err := queries.CreateIncidentLog(ctx, &models.CreateIncidentLogParams{
			IncidentID:  incidentID,
			Status:      models.IncidentStatusOpen,
			Description: params.Description,
			CreatedBy:   userID,
		})
		if err != nil {
			return 0, fmt.Errorf("create initial incident log: %w", err)
		}
		if err := insertIncidentLogImages(ctx, queries, logID, params.Images); err != nil {
			return 0, err
		}

		return incidentID, nil
	})
	if err != nil {
		return 0, err
	}
	return createdID, nil
}

func countSpecificLocations(locations ...*int64) int {
	count := 0
	for _, location := range locations {
		if location != nil {
			count++
		}
	}
	return count
}
