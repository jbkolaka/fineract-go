package jpa

import "reflect"

// CriteriaQueryFactory provides helpers for building JPA Criteria queries and
// reading pages.
//
// In Java this is a Spring @Component using the JPA Criteria API (EntityManager,
// CriteriaBuilder, CriteriaQuery, Root, Predicate, Order, TypedQuery) and
// Spring Data's Specification/Page/Pageable/PageableExecutionUtils. Go has no
// JPA — the Go equivalent is your query layer (GORM, ent, sqlc, squirrel, or raw
// SQL with query builders), and the pagination/count logic is reimplemented
// against your data-access API. The Go conversion keeps the method structure
// with placeholder JPA-like types (the same placeholders used in the earlier
// repository conversions).
type CriteriaQueryFactory struct {
	entityManager EntityManager
}

func NewCriteriaQueryFactory(entityManager EntityManager) *CriteriaQueryFactory {
	return &CriteriaQueryFactory{entityManager: entityManager}
}

// OrdersFromPageable builds the sort orders from the pageable's sort.
//
// Without a default order.
func (f *CriteriaQueryFactory) OrdersFromPageable(pageable *Pageable, cb CriteriaBuilder, root Root) []Order {
	return f.OrdersFromPageableWithDefault(pageable, cb, root, func() *Order { return nil })
}

// OrdersFromPageableWithDefault builds the sort orders from the pageable's
// sort, falling back to the default order supplier when the pageable is
// unsorted.
func (f *CriteriaQueryFactory) OrdersFromPageableWithDefault(pageable *Pageable, cb CriteriaBuilder, root Root, defaultOrderSupplier func() *Order) []Order {
	orders := make([]Order, 0)
	sort := pageable.Sort()
	if sort.IsSorted() {
		for _, order := range sort.Orders() {
			if order.IsAscending() {
				orders = append(orders, cb.Asc(root.Get(order.Property())))
			} else {
				orders = append(orders, cb.Desc(root.Get(order.Property())))
			}
		}
	} else {
		if defaultOrder := defaultOrderSupplier(); defaultOrder != nil {
			orders = append(orders, *defaultOrder)
		}
	}
	return orders
}

// ReadPage executes the query and returns a page with the total count.
//
// The Java uses Spring Data's PageableExecutionUtils (a lazy count — the count
// query only runs if the page might not be complete; if the page has fewer
// results than the page size, the total is the result count). The Go version
// mirrors that with the lazy-count callback.
func (f *CriteriaQueryFactory) ReadPage(query TypedQuery, domainClass reflect.Type, pageable *Pageable, spec Specification) *Page {
	if pageable.IsPaged() {
		query.SetFirstResult(int(pageable.Offset()))
		query.SetMaxResults(pageable.PageSize())
	}
	results := query.GetResultList()
	return pageableExecutionUtilsGetPage(results, pageable, func() int64 {
		return executeCountQuery(f.getCountQuery(spec, domainClass))
	})
}

// executeCountQuery sums the count query's results.
func executeCountQuery(query TypedQuery) int64 {
	totals := query.GetResultList()
	var total int64
	for _, element := range totals {
		if n, ok := element.(int64); ok {
			total += n
		}
	}
	return total
}

// getCountQuery builds the count query for the given specification and domain
// class.
func (f *CriteriaQueryFactory) getCountQuery(spec Specification, domainClass reflect.Type) TypedQuery {
	builder := f.entityManager.GetCriteriaBuilder()
	query := builder.CreateQueryCount()

	root := query.From(domainClass)

	f.ApplySpecificationToCriteria(root, spec, query)

	if query.IsDistinct() {
		query.Select(builder.CountDistinct(root))
	} else {
		query.Select(builder.Count(root))
	}

	// Remove all Orders the Specifications might have applied
	query.OrderBy([]Order{})

	return f.entityManager.CreateQuery(query)
}

// ApplySpecificationToCriteria applies the specification's predicate to the
// query and returns the root.
func (f *CriteriaQueryFactory) ApplySpecificationToCriteria(root Root, spec Specification, query CriteriaQuery) Root {
	builder := f.entityManager.GetCriteriaBuilder()
	predicate := spec.ToPredicate(root, query, builder)

	if predicate != nil {
		query.Where(predicate)
	}

	return root
}
