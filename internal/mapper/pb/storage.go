package mapperpb

import (
	. "github.com/icza/gox/gox"
	"github.com/twpayne/go-geom/encoding/geojson"
	"google.golang.org/protobuf/types/known/timestamppb"

	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	storagev1 "github.com/anchoranger/harbour/gen/harbour/storage/v1"
	"github.com/anchoranger/harbour/internal/mapper"
)

func MapToStorage(v *models.ListStoragesRow, wharfsMap map[int64]*models.Wharf) *storagev1.Storage {
	return &storagev1.Storage{
		Id:   v.ID,
		Type: MapToStorageType(v.Type),
		Name: v.Name,
		Area: IfFunc(v.Area != nil, func() []byte {
			return First(geojson.Marshal(v.Area))
		}, mapper.NilFunc),
		Usage: v.Usage,
		Wharf: IfFunc(wharfsMap != nil,
			func() *typesv1.Wharf {
				if wharf, ok := wharfsMap[v.ID]; ok {
					return MapToWharf(wharf)
				}
				return &typesv1.Wharf{Id: v.ID}
			}, func() *typesv1.Wharf {
				return &typesv1.Wharf{Id: v.ID}
			}),
		CreatedAt: timestamppb.New(v.CreatedAt),
		DeletedAt: IfFunc(v.DeletedAt != nil,
			func() *timestamppb.Timestamp { return timestamppb.New(*v.DeletedAt) },
			mapper.NilFunc,
		),
	}
}
