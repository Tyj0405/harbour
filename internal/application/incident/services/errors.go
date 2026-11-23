package services

import "errors"

var (
	ErrIncidentLogNotFound = errors.New("incident log not found")
	ErrLastIncidentLog     = errors.New("keep at least one incident log; delete the incident to remove the entire record")
	ErrInvalidStatus       = errors.New("invalid incident status")
	ErrIncidentNotFound    = errors.New("incident not found")
	ErrInvalidLocation     = errors.New("location does not belong to the selected port")
	ErrInvalidFile         = errors.New("attachment file does not exist")
	ErrDuplicateFile       = errors.New("the same attachment file was provided more than once")
)
