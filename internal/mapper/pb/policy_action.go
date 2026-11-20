package mapperpb

import (
	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func MapToPolicyAction(v models.PolicyAction) typesv1.PolicyAction {
	switch v {
	case models.PolicyActionAllow:
		return typesv1.PolicyAction_POLICY_ACTION_ALLOW
	case models.PolicyActionDeny:
		return typesv1.PolicyAction_POLICY_ACTION_DENY
	default:
		return typesv1.PolicyAction_POLICY_ACTION_UNSPECIFIED
	}
}
