package data

import "github.com/kazmi/blog/api/internal/validator"

type Pagination struct {
	Page     int
	PageSize int
}

func ValidatePagination(v *validator.Validator, p Pagination) {
	v.Check(p.Page > 0, "page", "must be greater than zero")
	v.Check(p.Page <= 10_000_000, "page", "must be a maximum of 10 million")
	v.Check(p.PageSize > 0, "page_size", "must be greater than zero")
	v.Check(p.PageSize <= 100, "page_size", "must be a maximum of 100")
}

func (p Pagination) limit() int {
	return p.PageSize
}

func (p Pagination) offset() int {
	return (p.Page - 1) * p.PageSize
}
