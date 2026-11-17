package mappersql

import (
	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func MapToVesselNavigationStatus(in typesv1.VesselNavigationStatus) models.NavigationStatus {
	switch in {
	case typesv1.VesselNavigationStatus_VESSEL_NAVIGATION_STATUS_UNSPECIFIED:
		return ""
	case typesv1.VesselNavigationStatus_VESSEL_NAVIGATION_STATUS_UNDERWAY:
		return models.NavigationStatusUnderway
	case typesv1.VesselNavigationStatus_VESSEL_NAVIGATION_STATUS_ANCHORED:
		return models.NavigationStatusAnchored
	case typesv1.VesselNavigationStatus_VESSEL_NAVIGATION_STATUS_MOORED:
		return models.NavigationStatusMoored
	default:
		return ""
	}
}
