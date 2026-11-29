package repository

import (
	"math"

	typesv1 "github.com/anchoranger/harbour/gen/harbour/types/v1"
)

type PaginationRequest struct {
	page     uint
	pageSize uint
}

func (p PaginationRequest) Page() uint {
	return p.page
}

func (p PaginationRequest) Pageu32() uint32 {
	return uint32(p.Page())
}

func (p PaginationRequest) PageSize() uint {
	return p.pageSize
}

func (p PaginationRequest) PageSizei32() int32 {
	return int32(p.PageSize())
}

func (p PaginationRequest) PageSizeu32() uint32 {
	return uint32(p.PageSize())
}

func (p PaginationRequest) Offset() uint {
	return (p.page - 1) * p.pageSize
}

func (p PaginationRequest) Offseti32() int32 {
	return int32(p.Offset())
}

func (p PaginationRequest) ToResult(total uint) PaginationResult {
	return PaginationResult{
		PaginationRequest: NewPagination(min(p.page, CalculateTotalPage(total, p.pageSize)), p.pageSize),
		total:             total,
	}
}

func CalculateTotalPage(total, pageSize uint) uint {
	if total == 0 {
		return 1
	}

	return (total-1)/max(pageSize, 1) + 1
}

func NewPagination(page, pageSize uint) PaginationRequest {
	return PaginationRequest{
		page:     max(page, 1),
		pageSize: max(pageSize, 1),
	}
}

func NewMaxPaginationRequest() PaginationRequest {
	return NewPagination(1, math.MaxUint)
}

func NewPaginationFromRequest(request *typesv1.PaginationRequest, defaultValue PaginationRequest) PaginationRequest {
	if request == nil {
		return defaultValue
	}
	return NewPagination(uint(request.Page), uint(request.PageSize))
}

type PaginationResult struct {
	PaginationRequest

	total uint
}

func (p PaginationResult) Total() uint {
	return p.total
}

func (p PaginationResult) Totalu32() uint32 {
	return uint32(p.Total())
}

func (p PaginationResult) TotalPage() uint {
	return CalculateTotalPage(p.total, p.pageSize)
}

func (p PaginationResult) TotalPageu32() uint32 {
	return uint32(p.TotalPage())
}

func (p PaginationResult) ToPagination[T any](values []T) Pagination[T] {
	return Pagination[T]{p, values}
}

type Pagination[T any] struct {
	PaginationResult

	Results []T
}

func (p Pagination[T]) NumberOfResults() uint {
	return uint(len(p.Results))
}

func (p Pagination[T]) NumberOfResultsu32() uint32 {
	return uint32(len(p.Results))
}
