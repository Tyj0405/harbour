package mapperpb

import (
	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func MapToVesselNavigationStatus(in models.NavigationStatus) typesv1.VesselNavigationStatus {
	switch in {
	case models.NavigationStatusUnderway:
		return typesv1.VesselNavigationStatus_VESSEL_NAVIGATION_STATUS_UNDERWAY
	case models.NavigationStatusAnchored:
		return typesv1.VesselNavigationStatus_VESSEL_NAVIGATION_STATUS_ANCHORED
	case models.NavigationStatusMoored:
		return typesv1.VesselNavigationStatus_VESSEL_NAVIGATION_STATUS_MOORED
	default:
		return typesv1.VesselNavigationStatus_VESSEL_NAVIGATION_STATUS_UNSPECIFIED
	}
}
