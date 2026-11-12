package handlers

import (
	"errors"

	"connectrpc.com/connect/v2"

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
		errors.Is(err, common.ErrInvalidPageSize),
		errors.Is(err, common.ErrInvalidPageOffset):
		return connect.NewError(connect.CodeInvalidArgument, err.Error())
	default:
		return common.ErrInternal
	}
}
