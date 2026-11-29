package repository

import (
	"testing"

	"gotest.tools/v3/assert"
)

func TestPaginationNormal(t *testing.T) {
	pagination := NewPagination(5, 50)

	assert.Equal(t, pagination.Page(), uint(5))
	assert.Equal(t, pagination.PageSize(), uint(50))
	assert.Equal(t, pagination.Offset(), uint(200))
}

func TestPaginationBadConstructorValue(t *testing.T) {
	pagination := NewPagination(0, 0)

	assert.Equal(t, pagination.Page(), uint(1))
	assert.Equal(t, pagination.PageSize(), uint(1))
	assert.Equal(t, pagination.Offset(), uint(0))
}

func TestPaginationRecalculateNormal(t *testing.T) {
	base := NewPagination(5, 50)
	pagination := base.ToResult(500)

	assert.Equal(t, pagination.Page(), uint(5))
	assert.Equal(t, pagination.PageSize(), uint(50))
	assert.Equal(t, pagination.Offset(), uint(200))
	assert.Equal(t, pagination.Total(), uint(500))
}

func TestPaginationRecalculateLess(t *testing.T) {
	base := NewPagination(5, 50)
	pagination := base.ToResult(100)

	assert.Equal(t, pagination.Page(), uint(2))
	assert.Equal(t, pagination.PageSize(), uint(50))
	assert.Equal(t, pagination.Offset(), uint(50))
	assert.Equal(t, pagination.Total(), uint(100))
}
