package mapperpb

import storagev1 "github.com/anchoranger/harbour/gen/harbour/storage/v1"

func MapToStorageType(v string) storagev1.StorageType {
	switch v {
	case "warehouse":
		return storagev1.StorageType_STORAGE_TYPE_WAREHOUSE
	case "container_yard":
		return storagev1.StorageType_STORAGE_TYPE_CONTAINER_YARD
	case "liquid_tank":
		return storagev1.StorageType_STORAGE_TYPE_LIQUID_TANK
	default:
		return storagev1.StorageType_STORAGE_TYPE_UNSPECIFIED
	}
}
