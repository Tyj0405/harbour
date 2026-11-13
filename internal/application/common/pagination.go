package common

import (
	"errors"
	"math"
)

const (
	DefaultPage     uint32 = 1
	DefaultPageSize uint32 = 20
	MaxPageSize     uint32 = 200
)

var (
	ErrInvalidPageSize   = errors.New("page size must be between 1 and 200")
	ErrInvalidPageOffset = errors.New("page number produces an offset that is too large")
	ErrInvalidTotalCount = errors.New("total count cannot be represented by the pagination response")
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

func NormalizePagination(page, pageSize uint32) (uint32, uint32, int64, error) {
	if page == 0 {
		page = DefaultPage
	}

	pageSize, err := NormalizePageSize(pageSize)
	if err != nil {
		return 0, 0, 0, err
	}

	offset := uint64(page-1) * uint64(pageSize)
	if offset > math.MaxInt64 {
		return 0, 0, 0, ErrInvalidPageOffset
	}
	return page, pageSize, int64(offset), nil

}

func PaginationTotals(totalCount int64, pageSize uint32) (uint32, uint32, error) {
	if totalCount < 0 || totalCount > math.MaxUint32 {
		return 0, 0, ErrInvalidTotalCount
	}

	totalPages := uint32(0)
	if totalCount > 0 {
		totalPages = uint32((uint64(totalCount) + uint64(pageSize) - 1) / uint64(pageSize))
	}
	return totalPages, uint32(totalCount), nil
}
