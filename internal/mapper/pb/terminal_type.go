package mapperpb

import (
	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func MapToTerminalType(v models.TerminalType) typesv1.TerminalType {
	switch v {
	case models.TerminalTypeCargo:
		return typesv1.TerminalType_TERMINAL_TYPE_CARGO
	case models.TerminalTypePassenger:
		return typesv1.TerminalType_TERMINAL_TYPE_PASSENGER
	default:
		return typesv1.TerminalType_TERMINAL_TYPE_UNSPECIFIED
	}
}
