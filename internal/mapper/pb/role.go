package mapperpb

import (
	. "github.com/icza/gox/gox"
	"github.com/icza/gox/slicesx"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/anchoranger/harbour/internal/mapper"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

type MapToRoleParams struct {
	*models.Role
	CreatedByName string
}

type MapToRolePoliciesParams struct {
	*models.RolesPolicy
	CreatedByName string
}

func MapToRole(role *MapToRoleParams, policies []*MapToRolePoliciesParams) *typesv1.Role {
	return &typesv1.Role{
		Id:     role.ID,
		Name:   role.Name,
		Remark: role.Remarks,
		CreatedBy: &typesv1.UserReference{
			Id:       role.ID,
			Username: role.CreatedByName,
		},
		CreatedAt: timestamppb.New(role.CreatedAt),
		DeletedAt: IfFunc(role.DeletedAt != nil, func() *timestamppb.Timestamp {
			return timestamppb.New(*role.DeletedAt)
		}, mapper.NilFunc),
		Policies: slicesx.Props(policies, func(v *MapToRolePoliciesParams) *typesv1.RolePolicy {
			return &typesv1.RolePolicy{
				Resource: typesv1.ResourcePolicy(v.Resource),
				Action:   MapToPolicyAction(v.Action),
				CreatedBy: &typesv1.UserReference{
					Id:       v.CreatedBy,
					Username: v.CreatedByName,
				},
				CreatedAt: timestamppb.New(v.CreatedAt),
			}
		}),
	}
}
