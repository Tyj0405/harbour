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

func MapToPortResult(v *repository.PortResults) *typesv1.Port {
	port := MapToPort(v.Port)

	if v.Anchorages != nil {
		port.Anchorages = slicesx.Props(v.Anchorages, func(v *repository.AnchorageResults) *typesv1.Anchorage {
			return MapToAnchorageResult(v)
		})
	}
	if v.Channels != nil {
		port.Channels = slicesx.Props(v.Channels, func(v *repository.ChannelResults) *typesv1.Channel {
			return MapToChannelResult(v)
		})
	}
	if v.Terminals != nil {
		port.Terminals = slicesx.Props(v.Terminals, func(v *repository.TerminalResults) *typesv1.Terminal {
			return MapToTerminalResult(v)
		})
	}

	return port
}
