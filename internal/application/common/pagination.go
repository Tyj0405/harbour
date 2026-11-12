package common

import (
	"errors"
	"math"
)

const (
	DefaultPageSize uint32 = 20
	MaxPageSize     uint32 = 100
)

var (
	ErrInvalidPageSize   = errors.New("page size must be between 1 and 100")
	ErrInvalidPageOffset = errors.New("page offset is too large")
)

func NormalizePageSize(pageSize uint32) (uint32, error) {
	if pageSize == 0 {
		return DefaultPageSize, nil
	}
	if pageSize > MaxPageSize {
		return 0, ErrInvalidPageSize
	}
	return pageSize, nil
}

func PageOffsetToInt64(offset uint64) (int64, error) {
	if offset > math.MaxInt64 {
		return 0, ErrInvalidPageOffset
	}
	return int64(offset), nil
}
