package pagination

import (
	"math"
	"portalnews/internal/core/domain/entity"
)

type PaginationInterface interface {
	AddPagination(page, perPage, pageCount, totalCount, first, last int) (*entity.Page, error)
}

type Options struct{}

func (o *Options) AddPagination(TotalData int, page int, perPage int) (*entity.Page, error) {
	newPage := page

	if newPage <= 0 {
		return nil, errorPage
	}

	limitdata := 10

	if perPage > 0 {
		limitdata = perPage
	}
	totalPage := int(math.Ceil(float64(TotalData) / float64(limitdata)))
	last := (newPage * limitdata)

}

func NewPagination() PaginationInterface {
	pagination := new(Options)
	return pagination
}
