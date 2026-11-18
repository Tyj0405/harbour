package mappersql

import (
	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func MapToVesselType(in typesv1.VesselType) models.VesselType {
	switch in {
	case typesv1.VesselType_VESSEL_TYPE_UNSPECIFIED:
		return ""
	case typesv1.VesselType_VESSEL_TYPE_CONTAINER:
		return models.VesselTypeContainer
	case typesv1.VesselType_VESSEL_TYPE_BREAKBULK:
		return models.VesselTypeBreakbulk
	case typesv1.VesselType_VESSEL_TYPE_BULK:
		return models.VesselTypeBulk
	case typesv1.VesselType_VESSEL_TYPE_REEFER:
		return models.VesselTypeReefer
	case typesv1.VesselType_VESSEL_TYPE_RORO:
		return models.VesselTypeRoro
	case typesv1.VesselType_VESSEL_TYPE_CRUISE:
		return models.VesselTypeCruise
	default:
		return ""
	}
}
