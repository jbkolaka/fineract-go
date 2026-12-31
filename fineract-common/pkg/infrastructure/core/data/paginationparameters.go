package data

import (
	"strconv"
	"strings"
)

// PaginationParameters holds pagination parameters.
type PaginationParameters struct {
	Paged     bool
	Offset    *int
	limit     *int
	orderBy   string
	sortOrder string
}

// NewPaginationParameters creates PaginationParameters.
func NewPaginationParameters(paged bool, offset, limit *int, orderBy, sortOrder string) *PaginationParameters {
	return &PaginationParameters{
		Paged:     paged,
		Offset:    offset,
		limit:     limit,
		orderBy:   orderBy,
		sortOrder: sortOrder,
	}
}

// GetOrderBy returns the validated orderBy (only plain column identifiers).
func (p *PaginationParameters) GetOrderBy() string {
	return validateOrderBy(p.orderBy)
}

// GetSortOrder returns the validated sortOrder (only ASC or DESC).
func (p *PaginationParameters) GetSortOrder() string {
	return validateSortOrder(p.sortOrder)
}

// RequestedOrderBy returns the orderBy as requested (for validators).
func (p *PaginationParameters) RequestedOrderBy() string {
	return p.orderBy
}

// RequestedSortOrder returns the sortOrder as requested (for validators).
func (p *PaginationParameters) RequestedSortOrder() string {
	return p.sortOrder
}

// GetLimit returns the limit, or the default if not set, or nil for unlimited.
func (p *PaginationParameters) GetLimit() *int {
	if p.limit == nil {
		defaultLimit := DefaultPageLimit
		return &defaultLimit
	}
	if *p.limit > 0 {
		return p.limit
	}
	return nil // unlimited (0 or less)
}

func (p *PaginationParameters) HasOrderBy() bool {
	return strings.TrimSpace(p.orderBy) != ""
}

func (p *PaginationParameters) HasSortOrder() bool {
	return strings.TrimSpace(p.sortOrder) != ""
}

func (p *PaginationParameters) HasLimit() bool {
	return p.limit != nil && *p.limit > 0
}

func (p *PaginationParameters) HasOffset() bool {
	return p.Offset != nil
}

func (p *PaginationParameters) OrderBySQL() string {
	var sql strings.Builder
	if p.HasOrderBy() {
		sql.WriteString(" order by ")
		sql.WriteString(p.GetOrderBy())
		if p.HasSortOrder() {
			sql.WriteString(" ")
			sql.WriteString(p.GetSortOrder())
		}
	}
	return sql.String()
}

func (p *PaginationParameters) LimitSQL() string {
	var sql strings.Builder
	if p.HasLimit() {
		sql.WriteString(" limit ")
		sql.WriteString(strconv.Itoa(*p.GetLimit()))
		if p.HasOffset() {
			sql.WriteString(" offset ")
			sql.WriteString(strconv.Itoa(*p.Offset))
		}
	}
	return sql.String()
}

func (p *PaginationParameters) PaginationSQL() string {
	var sqlBuilder strings.Builder
	if p.HasOrderBy() {
		sqlBuilder.WriteString(" ")
		sqlBuilder.WriteString(p.OrderBySQL())
	}
	if p.HasLimit() {
		sqlBuilder.WriteString(" ")
		sqlBuilder.WriteString(p.LimitSQL())
	}
	return sqlBuilder.String()
}
