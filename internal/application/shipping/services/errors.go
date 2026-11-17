package services

import "errors"

var (
	ErrShippingListNotFound      = errors.New("shipping list not found")
	ErrShippingItemNotFound      = errors.New("shipping item not found")
	ErrShippingItemImageNotFound = errors.New("shipping item image not found")
	ErrPortNotFound              = errors.New("port not found")
	ErrCompanyNotFound           = errors.New("company not found")
	ErrShippingCompanyNotFound   = errors.New("shipping company not found")
	ErrCargoNotFound             = errors.New("one or more cargos do not exist")
	ErrAddressNotFound           = errors.New("one or more route addresses do not exist")
	ErrDuplicateCargo            = errors.New("the same cargo was provided more than once")
	ErrDuplicateShippingItemID   = errors.New("each shipping item must have a different ID")
	ErrShippingItemIDInUse       = errors.New("shipping item ID is already in use")
	ErrDuplicateRouteOrder       = errors.New("shipping route order numbers must be unique")
)
