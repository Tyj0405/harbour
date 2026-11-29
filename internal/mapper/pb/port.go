package mapperpb

import (
	. "github.com/icza/gox/gox"
	"github.com/twpayne/go-geom/encoding/geojson"
	"google.golang.org/protobuf/types/known/timestamppb"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
	"github.com/anchoranger/harbour/internal/mapper"
)

func MapToPort(v *models.Port) *typesv1.Port {
	return &typesv1.Port{
		Id:       v.ID,
		Name:     v.Name,
		Callsign: v.Callsign,
		Area: IfFunc(v.Area != nil, func() []byte {
			return First(geojson.Marshal(v.Area))
		}, mapper.NilFunc),
		CreatedAt: timestamppb.New(v.CreatedAt),
		DeletedAt: IfFunc(v.DeletedAt != nil,
			func() *timestamppb.Timestamp { return timestamppb.New(*v.DeletedAt) },
			mapper.NilFunc,
		),
	}
}
