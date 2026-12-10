package models

import "errors"

type Pagination struct {
	Page  int
	Limit int
}

var (
	ErrInvalidPagination = errors.New("invalid pagination parameters")
)

func (p Pagination) Offset() (int, error) {
	if p.Page <= 0 || p.Limit <= 0 {
		return 0, ErrInvalidPagination
	}

	return (p.Page - 1) * p.Limit, nil
}

func (p Pagination) TotalPages(total int) int {
	if p.Limit <= 0 {
		return 1
	}

	result := (total + p.Limit - 1) / p.Limit
	if result == 0 {
		return 1
	}
	return result
}
