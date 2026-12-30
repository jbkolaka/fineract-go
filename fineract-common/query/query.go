// Package query provides a small QueryDSL-style query builder used by the
// translated read-platform services.
package query

import "fmt"

// Field identifies a column in a table.
type Field struct {
	Table string
	Name  string
}

func (f Field) key() string {
	if f.Table == "" {
		return f.Name
	}
	return f.Table + "." + f.Name
}

// Predicate is a column expression used in WHERE or JOIN clauses.
type Predicate struct {
	Field Field
	Op    string
	Value any
}

func (f Field) Eq(value any) Predicate {
	return Predicate{Field: f, Op: "eq", Value: value}
}

func (f Field) Like(value string) Predicate {
	return Predicate{Field: f, Op: "like", Value: value}
}

func (f Field) IsTrue() Predicate {
	return Predicate{Field: f, Op: "true"}
}

func (f Field) IsFalse() Predicate {
	return Predicate{Field: f, Op: "false"}
}

// OrderSpec is an ORDER BY term.
type OrderSpec struct {
	Field     Field
	Ascending bool
}

func (f Field) Asc() OrderSpec {
	return OrderSpec{Field: f, Ascending: true}
}

func (f Field) Desc() OrderSpec {
	return OrderSpec{Field: f, Ascending: false}
}

// CAccountNumberFormatTable exposes the columns of c_account_number_format.
type CAccountNumberFormatTable struct {
	ID              Field
	AccountTypeEnum Field
	PrefixTypeEnum  Field
	PrefixCharacter Field
}

var CAccountNumberFormat = CAccountNumberFormatTable{
	ID:              Field{Table: "c_account_number_format", Name: "id"},
	AccountTypeEnum: Field{Table: "c_account_number_format", Name: "account_type_enum"},
	PrefixTypeEnum:  Field{Table: "c_account_number_format", Name: "prefix_type_enum"},
	PrefixCharacter: Field{Table: "c_account_number_format", Name: "prefix_character"},
}

// QMCode models the m_code table used by QueryDSL.
type QMCode struct {
	Alias           string
	ID              Field
	CodeName        Field
	IsSystemDefined Field
}

func newQMCodeValue(alias string) QMCode {
	if alias == "" {
		alias = "m_code"
	}
	return QMCode{
		Alias:           alias,
		ID:              Field{Table: alias, Name: "id"},
		CodeName:        Field{Table: alias, Name: "code_name"},
		IsSystemDefined: Field{Table: alias, Name: "is_system_defined"},
	}
}

func NewQMCode(alias string) *QMCode {
	t := newQMCodeValue(alias)
	return &t
}

// MCode is the default m_code table alias.
var MCode = newQMCodeValue("m_code")

// QMCodeValue models the m_code_value table used by QueryDSL.
type QMCodeValue struct {
	Alias           string
	ID              Field
	CodeID          Field
	CodeValue       Field
	CodeDescription Field
	OrderPosition   Field
	IsActive        Field
	IsMandatory     Field
}

func newQMCodeValueTable(alias string) QMCodeValue {
	if alias == "" {
		alias = "m_code_value"
	}
	return QMCodeValue{
		Alias:           alias,
		ID:              Field{Table: alias, Name: "id"},
		CodeID:          Field{Table: alias, Name: "code_id"},
		CodeValue:       Field{Table: alias, Name: "code_value"},
		CodeDescription: Field{Table: alias, Name: "code_description"},
		OrderPosition:   Field{Table: alias, Name: "order_position"},
		IsActive:        Field{Table: alias, Name: "is_active"},
		IsMandatory:     Field{Table: alias, Name: "is_mandatory"},
	}
}

func NewQMCodeValue(alias string) *QMCodeValue {
	t := newQMCodeValueTable(alias)
	return &t
}

// Row holds values for one result row keyed by column name.
type Row struct {
	values map[string]any
}

// NewRow constructs a row from column values keyed by Field.
func NewRow(values map[Field]any) *Row {
	m := make(map[string]any, len(values))
	for f, v := range values {
		m[f.key()] = v
	}
	return &Row{values: m}
}

func (r *Row) Get(field Field) any {
	if r == nil || r.values == nil {
		return nil
	}
	return r.values[field.key()]
}

// SQLQueryFactory creates QueryDSL-style select queries.
type SQLQueryFactory struct{}

func NewSQLQueryFactory() *SQLQueryFactory {
	return &SQLQueryFactory{}
}

type SelectQuery struct {
	fields  []Field
	from    string
	joins   []string
	where   []Predicate
	orderBy []OrderSpec
	fetchFn func(where []Predicate) ([]*Row, error)
}

func (f *SQLQueryFactory) Select(fields ...Field) *SelectQuery {
	return &SelectQuery{fields: fields}
}

func tableName(table any) string {
	switch t := table.(type) {
	case CAccountNumberFormatTable:
		return "c_account_number_format"
	case *CAccountNumberFormatTable:
		return "c_account_number_format"
	case QMCode:
		return t.Alias
	case *QMCode:
		if t != nil {
			return t.Alias
		}
	case QMCodeValue:
		return t.Alias
	case *QMCodeValue:
		if t != nil {
			return t.Alias
		}
	case string:
		return t
	}
	return ""
}

func (q *SelectQuery) From(table any) *SelectQuery {
	q.from = tableName(table)
	return q
}

func (q *SelectQuery) InnerJoin(table any) *SelectQuery {
	if name := tableName(table); name != "" {
		q.joins = append(q.joins, name)
	}
	return q
}

func (q *SelectQuery) On(predicates ...Predicate) *SelectQuery {
	q.where = append(q.where, predicates...)
	return q
}

func (q *SelectQuery) Where(predicates ...Predicate) *SelectQuery {
	q.where = append(q.where, predicates...)
	return q
}

func (q *SelectQuery) OrderBy(specs ...OrderSpec) *SelectQuery {
	q.orderBy = append(q.orderBy, specs...)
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
