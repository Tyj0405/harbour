package mapperpb

import (
	. "github.com/icza/gox/gox"
	"google.golang.org/protobuf/types/known/timestamppb"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func MapToUser(item *models.User) *typesv1.User {
	return &typesv1.User{
		Id:       item.ID,
		Username: item.Username,
		Email: IfFunc(item.Email != nil, func() string {
			return *item.Email
		}, func() string {
			return ""
		}),
		DisplayName: item.DisplayName,
		PhoneNumber: item.PhoneNumber,
		CreatedAt:   timestamppb.New(item.CreatedAt),
		DeletedAt: IfFunc(item.DeletedAt != nil,
			func() *timestamppb.Timestamp { return timestamppb.New(*item.DeletedAt) },
			func() *timestamppb.Timestamp { return nil },
		),
	}
}
