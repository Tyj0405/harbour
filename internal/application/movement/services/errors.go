package services

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/anchoranger/harbour/internal/application/common"
)

var (
	ErrMovementVesselMismatch    = errors.New("this movement already uses another vessel; select the same vessel or edit the movement first")
	ErrShippingListNotFound      = errors.New("shipping list not found")
	ErrShippingMovementNotFound  = errors.New("shipping movement not found")
	ErrShippingMovementExists    = errors.New("shipping movement already exists")
	ErrShippingItemNotFound      = errors.New("shipping item not found")
	ErrShippingItemImageNotFound = errors.New("shipping item image not found")
	ErrCargoNotInShippingList    = errors.New("one or more cargos do not belong to the shipping list")
	ErrVesselNotFound            = errors.New("vessel not found")
	ErrDuplicateCargo            = errors.New("this cargo has already been recorded for this movement")
	ErrInvalidMovementType       = errors.New("invalid shipping movement type")
)

func movementConstraintError(err error) error {
	var databaseError *pgconn.PgError
	if !errors.As(err, &databaseError) {
		return err
	}
	switch databaseError.ConstraintName {
	case "onloading_labels_shipping_label_id_fkey",
		"unloading_labels_shipping_label_id_fkey":
		return ErrShippingListNotFound
	case "onloading_labels_vessel_id_fkey",
		"unloading_labels_vessel_id_fkey":
		return ErrVesselNotFound
	case "onloading_list_item_images_file_id_fkey",
		"unloading_list_item_images_file_id_fkey":
		return common.ErrFileNotFound
	case "onloading_labels_pkey", "unloading_labels_pkey":
		return ErrShippingMovementExists
	case "onloading_list_items_onloading_label_id_cargo_id_key",
		"unloading_list_items_unloading_label_id_cargo_id_key":
		return ErrDuplicateCargo
	default:
		return err
	}
}
