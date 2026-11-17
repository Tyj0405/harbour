package services

import (
	"fmt"

	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func duplicateIDs(ids []int64) bool {
	seen := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		if _, exists := seen[id]; exists {
			return true
		}
		seen[id] = struct{}{}
	}
	return false
}

func movementTypeToDatabase(value typesv1.ShippingMovementType) (string, error) {
	switch value {
	case typesv1.ShippingMovementType_SHIPPING_MOVEMENT_TYPE_ONLOADING:
		return "onloading", nil
	case typesv1.ShippingMovementType_SHIPPING_MOVEMENT_TYPE_UNLOADING:
		return "unloading", nil
	default:
		return "", ErrInvalidMovementType
	}
}

func movementTypeFromDatabase(value string) (typesv1.ShippingMovementType, error) {
	switch value {
	case "onloading":
		return typesv1.ShippingMovementType_SHIPPING_MOVEMENT_TYPE_ONLOADING, nil
	case "unloading":
		return typesv1.ShippingMovementType_SHIPPING_MOVEMENT_TYPE_UNLOADING, nil
	default:
		return typesv1.ShippingMovementType_SHIPPING_MOVEMENT_TYPE_UNSPECIFIED,
			fmt.Errorf("%w: %q", ErrInvalidMovementType, value)
	}
}
