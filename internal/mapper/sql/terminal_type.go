package mappersql

import (
	models "github.com/anchoranger/harbour/gen/dbsqlc/multitenant"
	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

func MapToTerminalType(v typesv1.TerminalType) models.TerminalType {
	var terminalType models.TerminalType
	switch v {
	case typesv1.TerminalType_TERMINAL_TYPE_CARGO:
		return models.TerminalTypeCargo
	case typesv1.TerminalType_TERMINAL_TYPE_PASSENGER:
		return models.TerminalTypePassenger
	default:
		return terminalType
	}
}
