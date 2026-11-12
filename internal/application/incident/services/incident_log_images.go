package services

import (
	"context"
	"fmt"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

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
