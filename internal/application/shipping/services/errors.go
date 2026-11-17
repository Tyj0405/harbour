package services

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/anchoranger/harbour/internal/application/common"
)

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
	ErrDuplicateRouteOrder       = errors.New("shipping route order numbers must be unique")
)

func shippingConstraintError(err error) error {
	var databaseError *pgconn.PgError
	if !errors.As(err, &databaseError) {
		return err
	}
	switch databaseError.ConstraintName {
	case "shipping_labels_port_id_fkey":
		return ErrPortNotFound
	case "shipping_labels_company_id_fkey":
		return ErrCompanyNotFound
	case "shipping_labels_shipping_company_id_fkey":
		return ErrShippingCompanyNotFound
	case "shipping_routes_address_id_fkey":
		return ErrAddressNotFound
	case "shipping_list_items_cargo_id_fkey":
		return ErrCargoNotFound
	case "shipping_list_item_images_file_id_fkey":
		return common.ErrFileNotFound
	case "shipping_routes_pkey":
		return ErrDuplicateRouteOrder
	case "shipping_list_items_shipping_label_id_cargo_id_key":
		return ErrDuplicateCargo
	default:
		return err
	}
}
