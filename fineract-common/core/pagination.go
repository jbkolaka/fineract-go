package core

import (
	"fmt"
	"strings"
)

// Page mirrors org.apache.fineract.infrastructure.core.service.Page.
type Page[T any] struct {
	TotalFilteredRecords int64 `json:"totalFilteredRecords"`
	PageItems            []T   `json:"pageItems"`
}

func NewPage[T any](items []T, total int64) Page[T] {
	if items == nil {
		items = make([]T, 0)
	}
	return Page[T]{
		TotalFilteredRecords: total,
		PageItems:            items,
	}
}

// PaginationParameters mirrors org.apache.fineract.infrastructure.core.service.PaginationParameters.
type PaginationParameters struct {
	Paged     bool
	Offset    int
	Limit     int
	OrderBy   string
	SortOrder string
}

const (
	DefaultPageLimit = 200
	MaxPageLimit     = 1000
)

// Normalize bounds offset/limit and validates sortOrder.
func (p *PaginationParameters) Normalize(allowedOrderBy map[string]string, defaultOrder string) error {
	if p.Offset < 0 {
		p.Offset = 0
	}
	if p.Limit <= 0 {
		p.Limit = DefaultPageLimit
	} else if p.Limit > MaxPageLimit {
		p.Limit = MaxPageLimit
	}
	so := strings.ToUpper(strings.TrimSpace(p.SortOrder))
	switch so {
	case "", "ASC":
		p.SortOrder = "ASC"
	case "DESC":
		p.SortOrder = "DESC"
	default:
		return &UnrecognizedQueryParamException{Key: "sortOrder", Value: p.SortOrder, SupportedValues: []any{"ASC", "DESC"}}
	}
	ob := strings.TrimSpace(p.OrderBy)
	if ob == "" {
		p.OrderBy = defaultOrder
		return nil
	}
	if len(allowedOrderBy) > 0 {
		col, ok := allowedOrderBy[ob]
		if !ok {
			allowed := make([]any, 0, len(allowedOrderBy))
			for k := range allowedOrderBy {
				allowed = append(allowed, k)
			}
			return &UnrecognizedQueryParamException{Key: "orderBy", Value: p.OrderBy, SupportedValues: allowed}
		}
		p.OrderBy = col
	} else {
		return fmt.Errorf("orderBy allowlist is required")
	}
	return nil
}

// SearchParameters mirrors org.apache.fineract.infrastructure.core.service.SearchParameters.
type SearchParameters struct {
	PaginationParameters
	SQLSearch       string
	OfficeID        *int64
	ExternalID      string
	Name            string
	Hierarchy       string
	FirstName       string
	LastName        string
	Status          string
	StaffID         *int64
	OrphansOnly     bool
	LegalForm       *int
	AccountNo       string
	ProductID       *int64
	FromDate        string
	ToDate          string
	AssociationList []string
}
