package role

import (
	"context"
	"slices"

	"github.com/icza/gox/slicesx"

	rolev1 "github.com/anchoranger/harbour/gen/harbour/role/v1"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
	"github.com/anchoranger/harbour/internal/application/common"
	"github.com/anchoranger/harbour/internal/auth"
	"github.com/anchoranger/harbour/internal/ctx/user"
	mapperpb "github.com/anchoranger/harbour/internal/mapper/pb"
)

func (handler *RoleHandler) GetSelfPolicies(ctx context.Context, _ *rolev1.GetSelfPoliciesRequest) (*rolev1.GetSelfPoliciesResponse, error) {
	userContext, ok := user.FromContext(ctx)
	if !ok || !userContext.IsAuthenticated(auth.AuthenticationStateImpersonate) {
		return nil, common.ErrUnauthenticated
	}

	var policies []*typesv1.BriefRolePolicy
	for _, role := range userContext.Roles {
		policies = slices.Concat(policies, slicesx.Props(role.Policies, func(v auth.Policy) *typesv1.BriefRolePolicy {
			return &typesv1.BriefRolePolicy{
				Resource: v.Resource,
				Action:   mapperpb.MapToPolicyAction(v.Action),
			}
		}))
	}

	return &rolev1.GetSelfPoliciesResponse{Policies: policies}, nil
}
