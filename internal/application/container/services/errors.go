package services

import "errors"

var (
	ErrContainerNotFound     = errors.New("container not found")
	ErrContainerSizeNotFound = errors.New("container size not found")
	ErrCargoNotFound         = errors.New("one or more cargos do not exist")
	ErrDuplicateCargo        = errors.New("the same cargo was provided more than once")
)
