package mapperpb

import (
	. "github.com/icza/gox/gox"
	"github.com/twpayne/go-geom/encoding/geojson"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/anchoranger/harbour/internal/repository"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
	"github.com/anchoranger/harbour/internal/mapper"
)

func MapToAnchorage(v *models.Anchorage) *typesv1.Anchorage {
	return &typesv1.Anchorage{
		Id:             v.ID,
		Name:           v.Name,
		Identification: v.Identification,
		Area: IfFunc(v.Area != nil, func() []byte {
			return First(geojson.Marshal(v.Area))
		}, mapper.NilFunc),
		MaximumLengthM:     v.MaximumLengthM,
		MaximumDraftDepthM: v.MaximumDraftDepthM,
		PortId:             v.PortID,
		CreatedAt:          timestamppb.New(v.CreatedAt),
		Deleted: IfFunc(v.DeletedAt != nil,
			func() *timestamppb.Timestamp { return timestamppb.New(*v.DeletedAt) },
			mapper.NilFunc,
		),
	}
}

func MapToAnchorageResult(v *repository.AnchorageResults) *typesv1.Anchorage {
	return MapToAnchorage(v.Anchorage)
}
