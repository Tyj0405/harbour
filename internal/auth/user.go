package auth

import (
	"encoding/json"

	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

type UserAuthenticationContext struct {
	UserClaims

	Username    string
	Email       *string
	DisplayName *string
	Roles       []RolePolicies

	Original *UserAuthenticationContext
}

type RolePolicies struct {
	Id       int64    `json:"id"`
	Name     string   `json:"name"`
	Policies []Policy `json:"policies"`
}

type Policy struct {
	Resource typesv1.ResourcePolicy `json:"resource"`
	Action   models.PolicyAction    `json:"action"`
}

type AuthenticationState uint8

const (
	AuthenticationStateTwoFactor AuthenticationState = iota
	AuthenticationStateImpersonate
	AuthenticationStateRefresh
	AuthenticationStateFull
)

func FromUserAndClaims(claims *UserClaims, view *models.GetUserRoleAndPoliciesRow) (*UserAuthenticationContext, error) {
	var roles []RolePolicies
	if err := json.Unmarshal(view.Roles, &roles); err != nil {
		return nil, err
	}

	return &UserAuthenticationContext{
		TenantId:            claims.TenantId,
		UserId:              view.ID,
		Username:            view.Username,
		Email:               view.Email,
		DisplayName:         view.DisplayName,
		JwtVersion:          view.JwtVersion,
		AuthenticationState: claims.AuthenticationState,
		Roles:               roles,
	}, nil
}

func (context *UserAuthenticationContext) IsAuthenticated(state AuthenticationState) bool {
	return context.AuthenticationState >= state
}

// CanAction checks whether the user can consume a resource based on the policy and action.
//
// The logic is as follows:
// - Checks any deny for explicit deny, and deny
// - Checks any allow for explicit allow, and allow
// - Else implicit deny
func (context *UserAuthenticationContext) CanAction(resourcePolicy typesv1.ResourcePolicy) bool {
	allowed := false
	for _, role := range context.Roles {
		for _, policy := range role.Policies {
			if policy.Resource == typesv1.ResourcePolicy_RESOURCE_POLICY_ADMIN {
				return true
			}

			if policy.Resource == resourcePolicy {
				switch policy.Action {
				case models.PolicyActionAllow:
					allowed = true
				case models.PolicyActionDeny:
					return false
				}
			}
		}
	}
	return allowed
}
