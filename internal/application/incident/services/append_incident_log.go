package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

type AppendIncidentLogParams struct {
	IncidentID  int64
	Status      typesv1.IncidentStatus
	Description string
	Remarks     *string
	Images      []*typesv1.ImageEvidenceAttachment
}

func (s *IncidentService) AppendIncidentLog(ctx context.Context, tenantID, userID int64, params AppendIncidentLogParams) (int64, error) {
	databaseStatus, err := incidentStatusToDatabase(params.Status)
	if err != nil {
		return 0, err
	}

	createdID, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (int64, error) {
		queries := models.New(tx)

		if _, err := queries.GetIncidentSummary(ctx, params.IncidentID); errors.Is(err, pgx.ErrNoRows) {
			return 0, ErrIncidentNotFound
		} else if err != nil {
			return 0, fmt.Errorf("get incident before appending log: %w", err)
		}
		if err := validateImageInputs(ctx, queries, params.Images); err != nil {
			return 0, err
		}

		logID, err := queries.CreateIncidentLog(ctx, &models.CreateIncidentLogParams{
			IncidentID:  params.IncidentID,
			Status:      databaseStatus,
			Description: params.Description,
			Remarks:     params.Remarks,
			CreatedBy:   userID,
		})
		if err != nil {
			return 0, fmt.Errorf("append incident log: %w", err)
		}
		if err := insertIncidentLogImages(ctx, queries, logID, params.Images); err != nil {
			return 0, err
		}

		return logID, nil
	})
	if err != nil {
		return 0, err
	}
	return createdID, nil
}
