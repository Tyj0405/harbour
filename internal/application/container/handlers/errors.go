package handlers

import (
	"errors"

	"connectrpc.com/connect/v2"

	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/application/container/services"
)

func containerServiceError(err error) error {
	switch {
	case errors.Is(err, services.ErrContainerNotFound):
		return connect.NewError(connect.CodeNotFound, err.Error())
	case errors.Is(err, services.ErrContainerSizeNotFound),
		errors.Is(err, services.ErrCargoNotFound),
		errors.Is(err, services.ErrDuplicateCargo):
		return connect.NewError(connect.CodeInvalidArgument, err.Error())
	default:
		return common.ErrInternal
	}
}
