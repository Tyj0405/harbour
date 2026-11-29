package mappersql

import storagev1 "github.com/anchoranger/harbour/gen/harbour/storage/v1"

func MapToStorageType(v storagev1.StorageType) string {
	switch v {
	case storagev1.StorageType_STORAGE_TYPE_WAREHOUSE:
		return "warehouse"
	case storagev1.StorageType_STORAGE_TYPE_CONTAINER_YARD:
		return "container_yard"
	case storagev1.StorageType_STORAGE_TYPE_LIQUID_TANK:
		return "liquid_tank"
	default:
		return ""
	}
}
