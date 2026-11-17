package mapperpb

import (
	. "github.com/icza/gox/gox"
	"github.com/twpayne/go-geom/encoding/geojson"
	"google.golang.org/protobuf/types/known/timestamppb"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

type MapToVesselParams struct {
	AnchorageName    *string
	ChannelName      *string
	BerthName        *string
	OwnerCompanyName *string
}

func MapToVessel(vessel *models.Vessel, navigation *models.VesselNavigationStatus, extras MapToVesselParams) *typesv1.Vessel {
	return &typesv1.Vessel{
		Id:        vessel.ID,
		Name:      vessel.Name,
		Type:      MapToVesselType(vessel.Type),
		Imo:       vessel.Imo,
		Mmsi:      vessel.Mmsi,
		Callsign:  vessel.Callsign,
		Dwt:       vessel.Dwt,
		CreatedAt: timestamppb.New(vessel.CreatedAt),
		DeletedAt: If(vessel.DeletedAt != nil, timestamppb.New(*vessel.DeletedAt), nil),
		Navigation: &typesv1.VesselNavigation{
			Geometry: First(geojson.Marshal(&navigation.Coordinate)),
			Status:   MapToVesselNavigationStatus(navigation.Status),
			Anchorage: If(navigation.AnchorageID != nil, &typesv1.LocationReference{
				Id:   *navigation.AnchorageID,
				Name: *extras.AnchorageName,
			}, nil),
			Channel: If(navigation.ChannelID != nil, &typesv1.LocationReference{
				Id:   *navigation.ChannelID,
				Name: *extras.ChannelName,
			}, nil),
			Berth: If(navigation.BerthID != nil, &typesv1.LocationReference{
				Id:   *navigation.BerthID,
				Name: *extras.BerthName,
			}, nil),
		},
		OwnerCompany: If(vessel.OwnerCompanyID != nil, &typesv1.CompanyReference{
			Id:   *vessel.OwnerCompanyID,
			Name: *extras.OwnerCompanyName,
		}, nil),
	}
}
