package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	incidentv1 "github.com/anchoranger/harbour/gen/harbour/incident/v1"
	notificationservices "github.com/anchoranger/harbour/internal/application/notification/services"
)

func (s *IncidentService) CreateIncident(ctx context.Context, tenantID, userID int64, request *incidentv1.CreateIncidentRequest) (*incidentv1.CreateIncidentResponse, error) {
	info := request.GetInfo()

	var berthID, wharfID, terminalID *int64
	switch location := info.GetSpecificLocationId().(type) {
	case *incidentv1.CreateIncident_BerthId:
		berthID = &location.BerthId
	case *incidentv1.CreateIncident_WharfId:
		wharfID = &location.WharfId
	case *incidentv1.CreateIncident_TerminalId:
		terminalID = &location.TerminalId
	}

	createdID, err := s.pool.WithTenantSchema(ctx, tenantID, func(ctx context.Context, tx pgx.Tx) (int64, error) {
		queries := models.New(tx)

		validateInfraIsCorrectPort, err := queries.IncidentLocationBelongsToPort(ctx, &models.IncidentLocationBelongsToPortParams{
			PortID:     info.GetPortId(),
			BerthID:    berthID,
			WharfID:    wharfID,
			TerminalID: terminalID,
		})
		if err != nil {
			return 0, fmt.Errorf("check incident location: %w", err)
		}
		if !validateInfraIsCorrectPort {
			return 0, ErrInvalidLocation
		}

		incidentID, err := queries.CreateIncident(ctx, &models.CreateIncidentParams{
			Description: info.GetDescription(),
			BerthID:     berthID,
			WharfID:     wharfID,
			TerminalID:  terminalID,
			PortID:      info.GetPortId(),
			CreatedBy:   userID,
		})
		if err != nil {
			return 0, fmt.Errorf("create incident: %w", err)
		}

		logID, err := queries.CreateIncidentLog(ctx, &models.CreateIncidentLogParams{
			IncidentID:  incidentID,
			Status:      models.IncidentStatusOpen,
			Description: info.GetDescription(),
			CreatedBy:   userID,
		})
		if err != nil {
			return 0, fmt.Errorf("create initial incident log: %w", err)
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

		administratorIDs, err := queries.ListAdministratorUserIDs(ctx)
		if err != nil {
			return 0, fmt.Errorf("list incident administrators: %w", err)
		}
		if err := notificationservices.CreateAutomaticNotification(
			ctx,
			queries,
			userID,
			fmt.Sprintf("New incident reported: INC-%d", incidentID),
			info.GetDescription(),
			administratorIDs...,
		); err != nil {
			return 0, err
		}

		return incidentID, nil
	})
	if err != nil {
		return nil, err
	}

	return &incidentv1.CreateIncidentResponse{CreatedId: createdID}, nil
}
