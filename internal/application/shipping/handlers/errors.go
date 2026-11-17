package handlers

import (
	"errors"

	"connectrpc.com/connect/v2"

	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/application/shipping/services"
)

func shippingServiceError(err error) error {
	switch {
	case errors.Is(err, services.ErrShippingListNotFound),
		errors.Is(err, services.ErrShippingItemNotFound),
		errors.Is(err, services.ErrShippingItemImageNotFound):
		return connect.NewError(connect.CodeNotFound, err.Error())
	case errors.Is(err, services.ErrShippingItemIDInUse):
		return connect.NewError(connect.CodeAlreadyExists, err.Error())
	case errors.Is(err, services.ErrPortNotFound),
		errors.Is(err, services.ErrCompanyNotFound),
		errors.Is(err, services.ErrShippingCompanyNotFound),
		errors.Is(err, services.ErrCargoNotFound),
		errors.Is(err, services.ErrAddressNotFound),
		errors.Is(err, common.ErrFileNotFound),
		errors.Is(err, services.ErrDuplicateCargo),
		errors.Is(err, services.ErrDuplicateShippingItemID),
		errors.Is(err, common.ErrDuplicateFile),
		errors.Is(err, services.ErrDuplicateRouteOrder):
		return connect.NewError(connect.CodeInvalidArgument, err.Error())
	default:
		return common.ErrInternal
	}
}
