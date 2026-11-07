package handlers

import (
	"errors"
	"strings"

	"connectrpc.com/connect"
	incidentv1 "github.com/anchoranger/harbour/gen/harbour/incident/v1"
	"github.com/anchoranger/harbour/internal/incident/services"
)

func incidentServiceError(err error) error {
	switch {
	case errors.Is(err, services.ErrIncidentNotFound):
		return connect.NewError(connect.CodeNotFound, err)
	case errors.Is(err, services.ErrInvalidLocation),
		errors.Is(err, services.ErrInvalidFile),
		errors.Is(err, services.ErrDuplicateFile),
		errors.Is(err, services.ErrInvalidStatus),
		errors.Is(err, services.ErrInvalidPageSize),
		errors.Is(err, services.ErrInvalidPageToken):
		return connect.NewError(connect.CodeInvalidArgument, err)
	default:
		return connect.NewError(connect.CodeInternal, err)
	}
}

func normalizedImages(images []*incidentv1.IncidentImageInput) []*incidentv1.IncidentImageInput {
	normalized := make([]*incidentv1.IncidentImageInput, 0, len(images))
	for _, image := range images {
		if image == nil {
			normalized = append(normalized, nil)
			continue
		}
		normalized = append(normalized, &incidentv1.IncidentImageInput{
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
