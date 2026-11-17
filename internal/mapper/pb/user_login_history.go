package mapperpb

import (
	"google.golang.org/protobuf/types/known/timestamppb"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func MapToUserLoginHistory(items []*models.UserAuthRecord) []*typesv1.UserLoginHistory {
	ret := make([]*typesv1.UserLoginHistory, len(items))
	for i, item := range items {
		ret[i] = &typesv1.UserLoginHistory{
			LoggedInAt: timestamppb.New(item.CreatedAt),
			IpAddress:  item.IpAddress,
		}
	}
	return ret
}
