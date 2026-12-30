// Package query provides a small QueryDSL-style query builder used by the
// translated read-platform services.
package query

import "fmt"

// Field identifies a column in a table.
type Field struct {
	Name string
}

// Predicate is a simple column comparison.
type Predicate struct {
	Field Field
	Value any
}

func (f Field) Eq(value any) Predicate {
	return Predicate{Field: f, Value: value}
}

// CAccountNumberFormatTable exposes the columns of c_account_number_format.
type CAccountNumberFormatTable struct {
	ID              Field
	AccountTypeEnum Field
	PrefixTypeEnum  Field
	PrefixCharacter Field
}

var CAccountNumberFormat = CAccountNumberFormatTable{
	ID:              Field{Name: "id"},
	AccountTypeEnum: Field{Name: "account_type_enum"},
	PrefixTypeEnum:  Field{Name: "prefix_type_enum"},
	PrefixCharacter: Field{Name: "prefix_character"},
}

// Row holds values for one result row keyed by column name.
type Row struct {
	values map[string]any
}

func (r *Row) Get(field Field) any {
	if r == nil || r.values == nil {
		return nil
	}
	return r.values[field.Name]
}

// SQLQueryFactory creates QueryDSL-style select queries.
type SQLQueryFactory struct{}

func NewSQLQueryFactory() *SQLQueryFactory {
	return &SQLQueryFactory{}
}

type SelectQuery struct {
	fields  []Field
	from    string
	where   []Predicate
	fetchFn func(where []Predicate) ([]*Row, error)
}

func (f *SQLQueryFactory) Select(fields ...Field) *SelectQuery {
	return &SelectQuery{fields: fields}
}

func (q *SelectQuery) From(table any) *SelectQuery {
	switch t := table.(type) {
	case CAccountNumberFormatTable:
		q.from = "c_account_number_format"
	case string:
		q.from = t
	}
	return q
}

func (q *SelectQuery) Where(predicates ...Predicate) *SelectQuery {
	q.where = append(q.where, predicates...)
	return q
}

func (q *SelectQuery) Fetch() ([]*Row, error) {
	if q.fetchFn != nil {
		return q.fetchFn(q.where)
	}
	return nil, fmt.Errorf("query.Fetch: no executor configured for %s", q.from)
}

func (q *SelectQuery) FetchOne() (*Row, error) {
	rows, err := q.Fetch()
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, nil
	}
	return rows[0], nil
}
