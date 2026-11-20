package mappersql

import (
	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func MapToPolicyAction(v typesv1.PolicyAction) models.PolicyAction {
	var ret models.PolicyAction
	switch v {
	case typesv1.PolicyAction_POLICY_ACTION_ALLOW:
		return models.PolicyActionAllow
	case typesv1.PolicyAction_POLICY_ACTION_DENY:
		return models.PolicyActionDeny
	default:
		return ret
	}
}
