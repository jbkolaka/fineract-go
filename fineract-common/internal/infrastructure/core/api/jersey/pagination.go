package pagination

import (
	"strconv"
	"strings"

	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/jpa"
)

// PageableFunction resolves a Pageable from the request query parameters.
//
// In Java this is a Jersey ValueParamProvider that injects a Spring Data
// Pageable into controller methods annotated with @Pagination. Go has no
// parameter injection framework of this kind, so this becomes a plain resolver
// that reads "page", "size" and "sort" from the query parameters.
type PageableFunction struct {
	pagination     *Pagination
	sortDefault    []string
	sortDirections []string
}

func NewPageableFunction(pagination *Pagination, sortDefault, sortDirections []string) *PageableFunction {
	return &PageableFunction{
		pagination:     pagination,
		sortDefault:    sortDefault,
		sortDirections: sortDirections,
	}
}

// Apply resolves a PageRequest from the request query parameters.
func (f *PageableFunction) Apply(queryParameters map[string][]string) *jpa.PageRequest {
	sortingOrders := make([]jpa.SortOrder, 0)

	page := 0
	pageSize := f.pagination.Size
	if f.pagination.Size > f.pagination.MaximumSize {
		pageSize = f.pagination.MaximumSize
	}
	size := pageSize
	var sort []string

	for key, list := range queryParameters {
		switch key {
		case "page":
			if len(list) > 0 {
				if p, err := strconv.Atoi(list[0]); err == nil {
					page = p
				}
			}
		case "size":
			if len(list) > 0 {
				if s, err := strconv.Atoi(list[0]); err == nil {
					size = s
				}
			}
		case "sort":
			sort = list
		}
	}

	if len(sort) > 0 {
		for _, propOrder := range sort {
			propOrderSplit := strings.Split(propOrder, ",")
			property := propOrderSplit[0]
			if len(propOrderSplit) == 1 {
				sortingOrders = append(sortingOrders, jpa.SortOrderBy(property))
			} else {
				direction := jpa.SortDirectionFromString(propOrderSplit[1])
				sortingOrders = append(sortingOrders, jpa.NewSortOrder(direction, property))
			}
		}
	}

	if len(sortingOrders) == 0 && len(f.sortDefault) > 0 {
		for i, sortStr := range f.sortDefault {
			direction := jpa.SortDirectionAsc
			if i < len(f.sortDirections) {
				direction = jpa.SortDirectionFromString(f.sortDirections[i])
			}
			sortingOrders = append(sortingOrders, jpa.NewSortOrder(direction, sortStr))
		}
	}

	// A request cannot ask for more rows than the maximum size. A size of 0 or
	// less gives the maximum size.
	pageLimit := f.pagination.MaximumSize
	if size > 0 && size <= f.pagination.MaximumSize {
		pageLimit = size
	}
	return jpa.NewPageRequest(page, pageLimit, sortingOrders)
}
