package mapperpb

import (
	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func MapToVesselType(in models.VesselType) typesv1.VesselType {
	switch in {
	case models.VesselTypeContainer:
		return typesv1.VesselType_VESSEL_TYPE_CONTAINER
	case models.VesselTypeBreakbulk:
		return typesv1.VesselType_VESSEL_TYPE_BREAKBULK
	case models.VesselTypeBulk:
		return typesv1.VesselType_VESSEL_TYPE_BULK
	case models.VesselTypeReefer:
		return typesv1.VesselType_VESSEL_TYPE_REEFER
	case models.VesselTypeRoro:
		return typesv1.VesselType_VESSEL_TYPE_RORO
	case models.VesselTypeCruise:
		return typesv1.VesselType_VESSEL_TYPE_CRUISE
	default:
		return typesv1.VesselType_VESSEL_TYPE_UNSPECIFIED
	}
}
