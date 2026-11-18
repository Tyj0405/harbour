package mapperpb

import (
	. "github.com/icza/gox/gox"
	"github.com/twpayne/go-geom/encoding/geojson"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/anchoranger/harbour/internal/mapper"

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
		DeletedAt: IfFunc(vessel.DeletedAt != nil,
			func() *timestamppb.Timestamp { return timestamppb.New(*vessel.DeletedAt) },
			mapper.NilFunc,
		),
		Navigation: &typesv1.VesselNavigation{
			Coordinate: IfFunc(navigation.Coordinate != nil, func() []byte { return First(geojson.Marshal(navigation.Coordinate)) }, mapper.NilFunc),
			Status:     MapToVesselNavigationStatus(navigation.Status),
			Anchorage: IfFunc(navigation.AnchorageID != nil,
				func() *typesv1.LocationReference {
					return &typesv1.LocationReference{
						Id:   *navigation.AnchorageID,
						Name: *extras.AnchorageName,
					}
				}, mapper.NilFunc),
			Channel: IfFunc(navigation.ChannelID != nil,
				func() *typesv1.LocationReference {
					return &typesv1.LocationReference{
						Id:   *navigation.ChannelID,
						Name: *extras.ChannelName,
					}
				}, mapper.NilFunc),
			Berth: IfFunc(navigation.BerthID != nil,
				func() *typesv1.LocationReference {
					return &typesv1.LocationReference{
						Id:   *navigation.BerthID,
						Name: *extras.BerthName,
					}
				}, mapper.NilFunc),
		},
		OwnerCompany: IfFunc(vessel.OwnerCompanyID != nil,
			func() *typesv1.CompanyReference {
				return &typesv1.CompanyReference{
					Id:   *vessel.OwnerCompanyID,
					Name: *extras.OwnerCompanyName,
				}
			}, mapper.NilFunc),
	}
}
