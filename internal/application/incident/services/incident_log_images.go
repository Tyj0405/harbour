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
		fileID := image.GetFileId()
		if _, exists := seenFileIDs[fileID]; exists {
			return ErrDuplicateFile
		}
		seenFileIDs[fileID] = struct{}{}

		exists, err := queries.FileExists(ctx, fileID)
		if err != nil {
			return fmt.Errorf("validate attachment file %d: %w", fileID, err)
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
