package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/icza/gox/slicesx"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/anchoranger/harbour/internal/mapper"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	incidentv1 "github.com/anchoranger/harbour/gen/harbour/incident/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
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

		// Check exists
		_, err := queries.GetIncidentLogForUpdate(ctx, request.Id)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrIncidentLogNotFound
		}
		if err != nil {
			return nil, fmt.Errorf("lock incident log: %w", err)
		}

		/*
		 Update info
		*/
		if err := queries.UpdateIncidentLog(ctx, &models.UpdateIncidentLogParams{
			LogID: request.Id, UpdateStatus: info.Status != nil, Status: status,
			Description: info.Description, UpdateRemarks: info.Remarks != nil, Remarks: info.GetRemarks(),
		}); err != nil {
			return nil, fmt.Errorf("update incident log: %w", err)
		}

		/*
		 Update images
		*/
		if info.ImageReplacement == nil {
			return nil, nil
		}

		// Removes then add back the relationship
		if err := queries.RemoveIncidentLogImages(ctx, request.Id); err != nil {
			return nil, err
		}

		if len(info.ImageReplacement.Items) == 0 {
			return nil, nil
		}

		err = queries.CreateIncidentLogImages(ctx, &models.CreateIncidentLogImagesParams{
			LogID:   request.Id,
			FileIds: slicesx.Props(info.ImageReplacement.Items, func(v *typesv1.ImageEvidenceAttachment) int64 { return v.FileId }),
			Remarks: slicesx.Props(info.ImageReplacement.Items, func(v *typesv1.ImageEvidenceAttachment) string { return mapper.SafeReference(v.Remarks, "") }),
		})
		if constraint, ok := errors.AsType[*pgconn.PgError](err); ok {
			if constraint.Code == "23503" {
				return nil, ErrInvalidFile
			}
			if constraint.Code == "23505" {
				return nil, ErrDuplicateFile
			}
		}
		if err != nil {
			return nil, fmt.Errorf("replace incident log attachments: %w", err)
		}

		return nil, nil
	})
	if err != nil {
		return nil, err
	}
	return &incidentv1.UpdateIncidentLogResponse{}, nil
}
