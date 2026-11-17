package mapperpb

import (
	. "github.com/icza/gox/gox"
	"google.golang.org/protobuf/types/known/timestamppb"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func MapToUser(item *models.User) *typesv1.User {
	return &typesv1.User{
		Id:          item.ID,
		Username:    item.Username,
		Email:       If(item.Email != nil, *item.Email, ""),
		DisplayName: item.DisplayName,
		PhoneNumber: item.PhoneNumber,
		CreatedAt:   timestamppb.New(item.CreatedAt),
		DeletedAt:   If(item.DeletedAt != nil, timestamppb.New(*item.DeletedAt), nil),
	}
}
