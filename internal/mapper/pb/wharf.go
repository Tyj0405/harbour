package mapperpb

import (
	. "github.com/icza/gox/gox"
	"github.com/twpayne/go-geom/encoding/geojson"
	"google.golang.org/protobuf/types/known/timestamppb"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
	"github.com/anchoranger/harbour/internal/mapper"
)

func MapToWharf(v *models.Wharf) *typesv1.Wharf {
	return &typesv1.Wharf{
		Id:             v.ID,
		Name:           v.Name,
		Identification: v.Identification,
		Area: IfFunc(v.Area != nil, func() []byte {
			return First(geojson.Marshal(v.Area))
		}, mapper.NilFunc),
		TerminalId: v.TerminalID,
		CreatedAt:  timestamppb.New(v.CreatedAt),
		DeletedAt: IfFunc(v.DeletedAt != nil,
			func() *timestamppb.Timestamp { return timestamppb.New(*v.DeletedAt) },
			mapper.NilFunc,
		),
	}
}
