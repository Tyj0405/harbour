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

func MapToLiquidTank(v *models.LiquidTank) *typesv1.LiquidTank {
	return &typesv1.LiquidTank{
		Id:   v.ID,
		Name: v.Name,
		Area: IfFunc(v.Area != nil, func() []byte {
			return First(geojson.Marshal(v.Area))
		}, mapper.NilFunc),
		MaximumVolumeL: v.MaximumVolumeL,
		WharfId:        v.WharfID,
		CreatedAt:      timestamppb.New(v.CreatedAt),
		DeletedAt: IfFunc(v.DeletedAt != nil,
			func() *timestamppb.Timestamp { return timestamppb.New(*v.DeletedAt) },
			mapper.NilFunc,
		),
	}
}

func MapToLiquidTankResult(v *repository.LiquidTankResults) *typesv1.LiquidTank {
	return MapToLiquidTank(v.LiquidTank)
}
