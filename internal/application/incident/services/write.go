package services

import (
	"context"
	"errors"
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

type AppendIncidentLogParams struct {
	IncidentID  int64
	Status      typesv1.IncidentStatus
	Description string
	Remarks     *string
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

func countSpecificLocations(locations ...*int64) int {
	count := 0
	for _, location := range locations {
		if location != nil {
			count++
		}
	}
	return count
}

func validateImageInputs(ctx context.Context, queries *models.Queries, images []*typesv1.ImageEvidenceAttachment) error {
	seenFileIDs := make(map[int64]struct{}, len(images))
	for _, image := range images {
		if image == nil || image.FileId <= 0 {
			return ErrInvalidFile
		}
		if _, exists := seenFileIDs[image.FileId]; exists {
			return ErrDuplicateFile
		}
		seenFileIDs[image.FileId] = struct{}{}

		exists, err := queries.FileExists(ctx, image.FileId)
		if err != nil {
			return fmt.Errorf("validate attachment file %d: %w", image.FileId, err)
		}
		if !exists {
			return ErrInvalidFile
		}
	}
	return nil
}

func insertIncidentLogImages(ctx context.Context, queries *models.Queries, incidentLogID int64, images []*typesv1.ImageEvidenceAttachment) error {
	for _, image := range images {
		if err := queries.CreateIncidentLogImage(ctx, &models.CreateIncidentLogImageParams{
			IncidentLogID: incidentLogID,
			FileID:        image.FileId,
			Remarks:       image.Remarks,
		}); err != nil {
			return fmt.Errorf("attach file %d to incident log: %w", image.FileId, err)
		}
	}
	return nil
}
