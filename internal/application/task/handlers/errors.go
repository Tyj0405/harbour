package handlers

import (
	"errors"

	"connectrpc.com/connect/v2"

	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/application/task/services"
)

func taskServiceError(err error) error {
	switch {
	case errors.Is(err, services.ErrTaskNotFound):
		return connect.NewError(connect.CodeNotFound, err.Error())
	case errors.Is(err, services.ErrAssignedUserNotFound),
		errors.Is(err, services.ErrPortNotFound),
		errors.Is(err, services.ErrInvalidStatus),
		errors.Is(err, services.ErrInvalidCalendarRange),
		errors.Is(err, common.ErrInvalidPageSize),
		errors.Is(err, common.ErrInvalidPageOffset):
		return connect.NewError(connect.CodeInvalidArgument, err.Error())
	default:
		return common.ErrInternal
	}
}
