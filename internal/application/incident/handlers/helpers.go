package handlers

import (
	"errors"
	"strings"

	"connectrpc.com/connect/v2"

	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/application/incident/services"
)

func incidentServiceError(err error) error {
	switch {
	case errors.Is(err, services.ErrIncidentNotFound):
		return connect.NewError(connect.CodeNotFound, err.Error())
	case errors.Is(err, services.ErrInvalidLocation),
		errors.Is(err, services.ErrInvalidFile),
		errors.Is(err, services.ErrDuplicateFile),
		errors.Is(err, services.ErrInvalidStatus),
		errors.Is(err, services.ErrInvalidPageSize),
		errors.Is(err, services.ErrInvalidPageToken):
		return connect.NewError(connect.CodeInvalidArgument, err.Error())
	default:
		return common.ErrInternal
	}
}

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
