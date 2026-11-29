package mapperpb

import (
	. "github.com/icza/gox/gox"
	"github.com/icza/gox/slicesx"
	"github.com/twpayne/go-geom/encoding/geojson"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/anchoranger/harbour/internal/repository"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
	"github.com/anchoranger/harbour/internal/mapper"
)

func MapToTerminal(v *models.Terminal) *typesv1.Terminal {
	return &typesv1.Terminal{
		Id:   v.ID,
		Name: v.Name,
		Type: MapToTerminalType(v.Type),
		Area: IfFunc(v.Area != nil, func() []byte {
			return First(geojson.Marshal(v.Area))
		}, mapper.NilFunc),
		PortId:    v.PortID,
		CreatedAt: timestamppb.New(v.CreatedAt),
		DeletedAt: IfFunc(v.DeletedAt != nil,
			func() *timestamppb.Timestamp { return timestamppb.New(*v.DeletedAt) },
			mapper.NilFunc,
		),
	}
}

func MapToTerminalResult(v *repository.TerminalResults) *typesv1.Terminal {
	terminal := MapToTerminal(v.Terminal)

	if v.Wharfs != nil {
		terminal.Wharfs = slicesx.Props(v.Wharfs, func(v *repository.WharfResults) *typesv1.Wharf {
			return MapToWharfResult(v)
		})
	}

	return terminal
}
