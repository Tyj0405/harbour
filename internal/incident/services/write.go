package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/anchoranger/harbour/gen/dbsqlc"
	incidentv1 "github.com/anchoranger/harbour/gen/harbour/incident/v1"
	"github.com/jackc/pgx/v5"
)

type CreateIncidentParams struct {
	Description string
	PortID      int64
	BerthID     *int64
	WharfID     *int64
	TerminalID  *int64
	CreatedBy   int64
	Images      []*incidentv1.IncidentImageInput
}

type AppendIncidentLogParams struct {
	IncidentID  int64
	Status      incidentv1.IncidentStatus
	Description string
	Remarks     *string
	Images      []*incidentv1.IncidentImageInput
}

type AppendIncidentLogResult struct {
	Log          *incidentv1.IncidentLog
	LatestStatus incidentv1.IncidentStatus
}

func (s *IncidentService) CreateIncident(ctx context.Context, params CreateIncidentParams) (*incidentv1.IncidentDetails, error) {
	tx, err := s.Db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin create incident transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	queries := dbsqlc.New(tx)
	belongsToPort, err := queries.IncidentLocationBelongsToPort(ctx, &dbsqlc.IncidentLocationBelongsToPortParams{
		PortID:     params.PortID,
		BerthID:    params.BerthID,
		WharfID:    params.WharfID,
		TerminalID: params.TerminalID,
	})
	if err != nil {
		return nil, fmt.Errorf("validate incident location: %w", err)
	}
	if belongsToPort == nil || !*belongsToPort {
		return nil, ErrInvalidLocation
	}
	if err := validateImageInputs(ctx, queries, params.Images); err != nil {
		return nil, err
	}

	incident, err := queries.CreateIncident(ctx, &dbsqlc.CreateIncidentParams{
		Description: params.Description,
		BerthID:     params.BerthID,
		WharfID:     params.WharfID,
		TerminalID:  params.TerminalID,
		PortID:      params.PortID,
		CreatedBy:   params.CreatedBy,
	})
	if err != nil {
		return nil, fmt.Errorf("create incident: %w", err)
	}

	initialLog, err := queries.CreateIncidentLog(ctx, &dbsqlc.CreateIncidentLogParams{
		IncidentID:  incident.ID,
		Status:      dbsqlc.IncidentStatusOpen,
		Description: params.Description,
	})
	if err != nil {
		return nil, fmt.Errorf("create initial incident log: %w", err)
	}
	if err := insertIncidentLogImages(ctx, queries, initialLog.ID, params.Images); err != nil {
		return nil, err
	}

	details, err := getIncidentDetails(ctx, tx, incident.ID)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit create incident transaction: %w", err)
	}
	return details, nil
}

func (s *IncidentService) AppendIncidentLog(ctx context.Context, params AppendIncidentLogParams) (*AppendIncidentLogResult, error) {
	databaseStatus, err := incidentStatusToDatabase(params.Status)
	if err != nil {
		return nil, err
	}

	tx, err := s.Db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin append incident log transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	queries := dbsqlc.New(tx)
	if _, err := queries.GetIncident(ctx, params.IncidentID); errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrIncidentNotFound
	} else if err != nil {
		return nil, fmt.Errorf("get incident before appending log: %w", err)
	}
	if err := validateImageInputs(ctx, queries, params.Images); err != nil {
		return nil, err
	}

	createdLog, err := queries.CreateIncidentLog(ctx, &dbsqlc.CreateIncidentLogParams{
		IncidentID:  params.IncidentID,
		Status:      databaseStatus,
		Description: params.Description,
		Remarks:     params.Remarks,
	})
	if err != nil {
		return nil, fmt.Errorf("append incident log: %w", err)
	}
	if err := insertIncidentLogImages(ctx, queries, createdLog.ID, params.Images); err != nil {
		return nil, err
	}

	details, err := getIncidentDetails(ctx, tx, params.IncidentID)
	if err != nil {
		return nil, err
	}
	var appendedLog *incidentv1.IncidentLog
	for _, log := range details.Logs {
		if log.Id == createdLog.ID {
			appendedLog = log
			break
		}
	}
	if appendedLog == nil {
		return nil, fmt.Errorf("new incident log %d was not returned", createdLog.ID)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit append incident log transaction: %w", err)
	}
	return &AppendIncidentLogResult{
		Log:          appendedLog,
		LatestStatus: details.Incident.LatestStatus,
	}, nil
}

func validateImageInputs(ctx context.Context, queries *dbsqlc.Queries, images []*incidentv1.IncidentImageInput) error {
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

func insertIncidentLogImages(ctx context.Context, queries *dbsqlc.Queries, incidentLogID int64, images []*incidentv1.IncidentImageInput) error {
	for _, image := range images {
		if err := queries.CreateIncidentLogImage(ctx, &dbsqlc.CreateIncidentLogImageParams{
			IncidentLogID: incidentLogID,
			FileID:        image.FileId,
			Remarks:       image.Remarks,
		}); err != nil {
			return fmt.Errorf("attach file %d to incident log: %w", image.FileId, err)
		}
	}
	return nil
}
