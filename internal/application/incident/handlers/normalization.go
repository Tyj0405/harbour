package handlers

import (
	"strings"

	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func normalizedImages(images []*typesv1.ImageEvidenceAttachment) []*typesv1.ImageEvidenceAttachment {
	normalized := make([]*typesv1.ImageEvidenceAttachment, 0, len(images))
	for _, image := range images {
		if image == nil {
			normalized = append(normalized, nil)
			continue
		}
		normalized = append(normalized, &typesv1.ImageEvidenceAttachment{
			FileId:  image.FileId,
			Remarks: normalizedOptionalText(image.Remarks),
		})
	}
	return normalized
}

func normalizedOptionalText(value *string) *string {
	if value == nil {
		return nil
	}
	normalized := strings.TrimSpace(*value)
	if normalized == "" {
		return nil
	}
	return &normalized
}
