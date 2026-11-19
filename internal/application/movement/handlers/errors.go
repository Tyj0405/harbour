package handlers

import (
	"errors"

	"connectrpc.com/connect/v2"

	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/application/movement/services"
)

func movementServiceError(err error) error {
	switch {
	case errors.Is(err, services.ErrShippingListNotFound),
		errors.Is(err, services.ErrShippingMovementNotFound),
		errors.Is(err, services.ErrShippingItemNotFound),
		errors.Is(err, services.ErrShippingItemImageNotFound):
		return connect.NewError(connect.CodeNotFound, err.Error())
	case errors.Is(err, services.ErrShippingMovementExists):
		return connect.NewError(connect.CodeAlreadyExists, err.Error())
	case errors.Is(err, services.ErrMovementVesselMismatch):
		return connect.NewError(connect.CodeFailedPrecondition, err.Error())
	case errors.Is(err, services.ErrCargoNotInShippingList),
		errors.Is(err, services.ErrVesselNotFound),
		errors.Is(err, common.ErrFileNotFound),
		errors.Is(err, services.ErrDuplicateCargo),
		errors.Is(err, services.ErrInvalidMovementType):
		return connect.NewError(connect.CodeInvalidArgument, err.Error())
	default:
		return common.ErrInternal
	}
}
