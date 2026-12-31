package pagination

import (
	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
)

// Pagination configures the default and maximum page size for a paginated
// endpoint.
//
// In Java this is a parameter annotation processed by the PageableParamProvider
// value provider. Go has no annotation-based parameter injection, so this
// becomes a plain struct that you pass to the pageable resolution helper (or
// configure per route).
type Pagination struct {
	Size        int
	MaximumSize int
}

// DefaultPagination returns the default pagination settings.
func DefaultPagination() *Pagination {
	return &Pagination{
		Size:        coredata.DefaultPageLimit,
		MaximumSize: coredata.MaxPageLimit,
	}
}

func NewPagination(size, maximumSize int) *Pagination {
	return &Pagination{
		Size:        size,
		MaximumSize: maximumSize,
	}
}
