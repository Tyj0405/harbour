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

func MapToWharfResult(v *repository.WharfResults) *typesv1.Wharf {
	wharf := MapToWharf(v.Wharf)

	if v.Berths != nil {
		wharf.Berths = slicesx.Props(v.Berths, func(v *repository.BerthResults) *typesv1.Berth {
			return MapToBerthResult(v)
		})
	}
	if v.Warehouses != nil {
		wharf.Warehouses = slicesx.Props(v.Warehouses, func(v *repository.WarehouseResults) *typesv1.Warehouse {
			return MapToWarehouseResult(v)
		})
	}
	if v.ContainerYards != nil {
		wharf.ContainerYards = slicesx.Props(v.ContainerYards, func(v *repository.ContainerYardResults) *typesv1.ContainerYard {
			return MapToContainerYardResult(v)
		})
	}
	if v.LiquidTanks != nil {
		wharf.LiquidTanks = slicesx.Props(v.LiquidTanks, func(v *repository.LiquidTankResults) *typesv1.LiquidTank {
			return MapToLiquidTankResult(v)
		})
	}

	return wharf
}
