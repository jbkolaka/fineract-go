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

func (f Field) Ne(value any) Predicate {
	return Predicate{Field: f, Op: "ne", Value: value}
}

func (f Field) Like(value string) Predicate {
	return Predicate{Field: f, Op: "like", Value: value}
}

func (f Field) IsNull() Predicate {
	return Predicate{Field: f, Op: "null"}
}

func (f Field) IsNotNull() Predicate {
	return Predicate{Field: f, Op: "notnull"}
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

// Table is implemented by query table descriptors.
type Table interface {
	TableName() string
}

// BasicTable is a simple named table descriptor.
type BasicTable struct {
	Name string
}

func NewTable(name string) BasicTable {
	return BasicTable{Name: name}
}

func (t BasicTable) TableName() string { return t.Name }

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

func (CAccountNumberFormatTable) TableName() string { return "c_account_number_format" }

// CConfigurationTable exposes the columns of c_configuration.
type CConfigurationTable struct {
	ID          Field
	Name        Field
	Enabled     Field
	Value       Field
	DateValue   Field
	Description Field
	StringValue Field
	IsTrapDoor  Field
}

var CConfiguration = CConfigurationTable{
	ID:          Field{Table: "c_configuration", Name: "id"},
	Name:        Field{Table: "c_configuration", Name: "name"},
	Enabled:     Field{Table: "c_configuration", Name: "enabled"},
	Value:       Field{Table: "c_configuration", Name: "value"},
	DateValue:   Field{Table: "c_configuration", Name: "date_value"},
	Description: Field{Table: "c_configuration", Name: "description"},
	StringValue: Field{Table: "c_configuration", Name: "string_value"},
	IsTrapDoor:  Field{Table: "c_configuration", Name: "is_trap_door"},
}

func (CConfigurationTable) TableName() string { return "c_configuration" }

// XRegisteredTableTable exposes the columns of x_registered_table.
type XRegisteredTableTable struct {
	RegisteredTableName Field
	Category            Field
}

var XRegisteredTable = XRegisteredTableTable{
	RegisteredTableName: Field{Table: "x_registered_table", Name: "registered_table_name"},
	Category:            Field{Table: "x_registered_table", Name: "category"},
}

func (XRegisteredTableTable) TableName() string { return "x_registered_table" }

// CExternalServiceTable exposes the columns of c_external_service.
type CExternalServiceTable struct {
	ID   Field
	Name Field
}

var CExternalService = CExternalServiceTable{
	ID:   Field{Table: "c_external_service", Name: "id"},
	Name: Field{Table: "c_external_service", Name: "name"},
}

func (CExternalServiceTable) TableName() string { return "c_external_service" }

// QCExternalService models the c_external_service table used by QueryDSL.
type QCExternalService struct {
	Alias string
	ID    Field
	Name  Field
}

func NewQCExternalService(alias string) *QCExternalService {
	if alias == "" {
		alias = "c_external_service"
	}
	return &QCExternalService{
		Alias: alias,
		ID:    Field{Table: alias, Name: "id"},
		Name:  Field{Table: alias, Name: "name"},
	}
}

func (t *QCExternalService) TableName() string {
	if t == nil {
		return ""
	}
	return t.Alias
}

// QCExternalServiceProperties models the c_external_service_properties table.
type QCExternalServiceProperties struct {
	Alias             string
	Name              Field
	Value             Field
	ExternalServiceID Field
}

func NewQCExternalServiceProperties(alias string) *QCExternalServiceProperties {
	if alias == "" {
		alias = "c_external_service_properties"
	}
	return &QCExternalServiceProperties{
		Alias:             alias,
		Name:              Field{Table: alias, Name: "name"},
		Value:             Field{Table: alias, Name: "value"},
		ExternalServiceID: Field{Table: alias, Name: "external_service_id"},
	}
}

func (t *QCExternalServiceProperties) TableName() string {
	if t == nil {
		return ""
	}
	return t.Alias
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

func (t QMCode) TableName() string { return t.Alias }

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

func (t QMCodeValue) TableName() string { return t.Alias }

// Tuple exposes values of one result row by column expression.
type Tuple interface {
	Get(field Field) any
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

// SQLExpression is a sub-select expression (for example EXISTS ...).
type SQLExpression struct {
	table  any
	alias  string
	exists bool
	or     []*SQLExpression
}

// SQLExpressionsSelectOne starts a SELECT 1 expression.
func SQLExpressionsSelectOne() *SQLExpression {
	return &SQLExpression{}
}

func (e *SQLExpression) From(table any) *SQLExpression {
	if e == nil {
		return e
	}
	e.table = table
	return e
}

func (e *SQLExpression) Exists() *SQLExpression {
	if e == nil {
		return e
	}
	e.exists = true
	return e
}

func (e *SQLExpression) Or(other *SQLExpression) *SQLExpression {
	if e == nil {
		return other
	}
	e.or = append(e.or, other)
	return e
}

func (e *SQLExpression) As(alias string) *SQLExpression {
	if e == nil {
		return e
	}
	e.alias = alias
	return e
}

// Projection describes a mapped select projection.
type Projection struct {
	Columns []any
	Map     func(Tuple) (any, error)
}

// NewProjection constructs a projection.
func NewProjection(columns []any, mapper func(Tuple) (any, error)) *Projection {
	return &Projection{Columns: columns, Map: mapper}
}

// SQLQueryFactory creates QueryDSL-style select queries.
type SQLQueryFactory struct{}

func NewSQLQueryFactory() *SQLQueryFactory {
	return &SQLQueryFactory{}
}

type SelectQuery struct {
	fields  []any
	from    string
	joins   []string
	where   []Predicate
	orderBy []OrderSpec
	fetchFn func(where []Predicate) ([]*Row, error)
}

func (f *SQLQueryFactory) Select(fields ...any) *SelectQuery {
	return &SelectQuery{fields: fields}
}

func tableName(table any) string {
	switch t := table.(type) {
	case Table:
		return t.TableName()
	case *CAccountNumberFormatTable:
		if t != nil {
			return "c_account_number_format"
		}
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

func (q *SelectQuery) Join(table any) *SelectQuery {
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
