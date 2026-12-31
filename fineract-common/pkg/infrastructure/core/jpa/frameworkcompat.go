package jpa

import "reflect"

// EntityManager is a minimal JPA EntityManager.
type EntityManager interface {
	GetCriteriaBuilder() CriteriaBuilder
	CreateQuery(q interface{}) TypedQuery
}

// CriteriaBuilder is a minimal CriteriaBuilder.
type CriteriaBuilder interface {
	Asc(x interface{}) Order
	Desc(x interface{}) Order
	CreateQueryCount() CriteriaQuery
	Count(x interface{}) interface{}
	CountDistinct(x interface{}) interface{}
}

// CriteriaQuery is a minimal CriteriaQuery.
type CriteriaQuery interface {
	From(domainClass reflect.Type) Root
	Where(p *Predicate)
	Select(x interface{})
	OrderBy(orders []Order)
	IsDistinct() bool
}

// Root is a minimal Root.
type Root interface {
	Get(property string) interface{}
}

// TypedQuery is a minimal TypedQuery.
type TypedQuery interface {
	SetFirstResult(int)
	SetMaxResults(int)
	GetResultList() []interface{}
}

// Order is a minimal Order.
type Order struct{}
func (o Order) IsAscending() bool { return true }

// Predicate is a minimal Predicate.
type Predicate struct{}

// Specification is a minimal Specification.
type Specification interface {
	ToPredicate(root Root, query CriteriaQuery, cb CriteriaBuilder) *Predicate
}

// Pageable is a minimal Pageable.
type Pageable struct{}
func (p *Pageable) Sort() *Sort { return &Sort{} }
func (p *Pageable) IsPaged() bool { return false }
func (p *Pageable) Offset() int64 { return 0 }
func (p *Pageable) PageSize() int { return 0 }

// Sort is a minimal Sort.
type Sort struct{}
func (s *Sort) IsSorted() bool { return false }
func (s *Sort) Orders() []SortOrder { return nil }

// SortOrder is a minimal sort order.
type SortOrder struct{}
func (o SortOrder) IsAscending() bool { return true }
func (o SortOrder) Property() string { return "" }

func pageableExecutionUtilsGetPage(results []interface{}, pageable *Pageable, countFn func() int64) *Page {
	return &Page{}
}

// Page is a minimal Page.
type Page struct{}

type SortDirection int

const SortDirectionAsc SortDirection = 1

func SortDirectionFromString(s string) SortDirection { return SortDirectionAsc }

func NewSortOrder(direction SortDirection, property string) SortOrder { return SortOrder{} }

func SortOrderBy(property string) SortOrder { return SortOrder{} }

type PageRequest struct{}

func NewPageRequest(page, size int, orders []SortOrder) *PageRequest { return &PageRequest{} }
