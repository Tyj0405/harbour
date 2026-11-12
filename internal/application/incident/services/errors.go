package services

import "errors"

var (
	ErrInvalidStatus    = errors.New("invalid incident status")
	ErrIncidentNotFound = errors.New("incident not found")
	ErrInvalidLocation  = errors.New("location does not belong to the selected port")
	ErrInvalidFile      = errors.New("attachment file does not exist")
	ErrDuplicateFile    = errors.New("the same attachment file was provided more than once")
)
