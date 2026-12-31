package database

import (
	"math/big"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service"
	"regexp"
	"strings"
)

// DatabaseSpecificSQLGenerator generates dialect-specific SQL fragments (escape,
// group concat, limit, date functions, casts, insert/update builders, etc.).
//
// In Java this uses QueryDSL's SQLTemplates (MySQL/PostgreSQL) for quoting and
// the DatabaseTypeResolver for the dialect. Go has no QueryDSL — the Go
// equivalent uses your query builder (squirrel, or raw SQL with the dialect
// checks). The Go conversion keeps the per-dialect logic (the isMySQL/
// isPostgreSQL branches) with the QueryDSL quoting replaced by the Go
// backtick/quote-identifier helpers.
type DatabaseSpecificSQLGenerator struct {
	databaseTypeResolver *DatabaseTypeResolver
	dataSource           DataSource
}

const InClauseMaxParams = 10_000

func NewDatabaseSpecificSQLGenerator(databaseTypeResolver *DatabaseTypeResolver, dataSource DataSource) *DatabaseSpecificSQLGenerator {
	return &DatabaseSpecificSQLGenerator{
		databaseTypeResolver: databaseTypeResolver,
		dataSource:           dataSource,
	}
}

func (g *DatabaseSpecificSQLGenerator) GetDialect() *DatabaseType {
	return g.databaseTypeResolver.DatabaseType()
}

func (g *DatabaseSpecificSQLGenerator) Escape(arg string) string {
	if g.databaseTypeResolver.IsMySQL() {
		return "`" + arg + "`"
	}
	if g.databaseTypeResolver.IsPostgreSQL() {
		return "\"" + arg + "\""
	}
	return arg
}

func (g *DatabaseSpecificSQLGenerator) FormatValue(columnType *JdbcJavaType, value string) string {
	if columnType.IsStringType() || columnType.IsAnyDateType() {
		return "'" + value + "'"
	}
	return value
}

func (g *DatabaseSpecificSQLGenerator) GroupConcat(arg string) string {
	if g.databaseTypeResolver.IsMySQL() {
		return "GROUP_CONCAT(" + arg + ")"
	}
	if g.databaseTypeResolver.IsPostgreSQL() {
		// STRING_AGG only works with strings
		return "STRING_AGG(" + arg + "::varchar, ',')"
	}
	panic(NewIllegalStateException("Database type is not supported for group concat " + g.databaseTypeResolver.DatabaseType().Name()))
}

func (g *DatabaseSpecificSQLGenerator) Limit(count int) string {
	return g.LimitWithOffset(count, 0)
}

func (g *DatabaseSpecificSQLGenerator) LimitWithOffset(count, offset int) string {
	if g.databaseTypeResolver.IsMySQL() {
		return "LIMIT " + itoa(offset) + "," + itoa(count)
	}
	if g.databaseTypeResolver.IsPostgreSQL() {
		return "LIMIT " + itoa(count) + " OFFSET " + itoa(offset)
	}
	panic(NewIllegalStateException("Database type is not supported for limit " + g.databaseTypeResolver.DatabaseType().Name()))
}

func (g *DatabaseSpecificSQLGenerator) CalcFoundRows() string {
	if g.databaseTypeResolver.IsMySQL() {
		return "SQL_CALC_FOUND_ROWS"
	}
	return ""
}

func (g *DatabaseSpecificSQLGenerator) CountLastExecutedQueryResult(sql string) string {
	if g.databaseTypeResolver.IsMySQL() {
		return "SELECT FOUND_ROWS()"
	}
	return g.CountQueryResult(sql)
}

func (g *DatabaseSpecificSQLGenerator) CountQueryResult(sql string) string {
	// Needs to remove the limit and offset
	limitRegex := regexp.MustCompile(`(?i)LIMIT\s+\d+`)
	offsetRegex := regexp.MustCompile(`(?i)OFFSET\s+\d+`)
	sql = strings.TrimSpace(offsetRegex.ReplaceAllString(limitRegex.ReplaceAllString(sql, ""), ""))
	return "SELECT COUNT(*) FROM (" + sql + ") AS temp"
}

func (g *DatabaseSpecificSQLGenerator) CurrentBusinessDate() string {
	date := service.GetBusinessLocalDate().Format(service.DefaultDateFormatter)
	if g.databaseTypeResolver.IsMySQL() {
		return "DATE('" + date + "')"
	}
	if g.databaseTypeResolver.IsPostgreSQL() {
		return "DATE '" + date + "'"
	}
	panic(NewIllegalStateException("Database type is not supported for current date " + g.databaseTypeResolver.DatabaseType().Name()))
}

func (g *DatabaseSpecificSQLGenerator) CurrentTenantDate() string {
	date := service.GetLocalDateOfTenant().Format(service.DefaultDateFormatter)
	if g.databaseTypeResolver.IsMySQL() {
		return "DATE('" + date + "')"
	}
	if g.databaseTypeResolver.IsPostgreSQL() {
		return "DATE '" + date + "'"
	}
	panic(NewIllegalStateException("Database type is not supported for current date " + g.databaseTypeResolver.DatabaseType().Name()))
}

func (g *DatabaseSpecificSQLGenerator) CurrentTenantDateTime() string {
	dateTime := service.GetLocalDateTimeOfTenant().Format(service.DefaultDateTimeFormatter)
	if g.databaseTypeResolver.IsMySQL() {
		return "TIMESTAMP('" + dateTime + "')"
	}
	if g.databaseTypeResolver.IsPostgreSQL() {
		return "TIMESTAMP '" + dateTime + "'"
	}
	panic(NewIllegalStateException("Database type is not supported for current date time " + g.databaseTypeResolver.DatabaseType().Name()))
}

func (g *DatabaseSpecificSQLGenerator) SubDate(date, multiplier, unit string) string {
	if g.databaseTypeResolver.IsMySQL() {
		return "DATE_SUB(" + date + ", INTERVAL " + multiplier + " " + unit + ")"
	}
	if g.databaseTypeResolver.IsPostgreSQL() {
		return "(" + date + "::TIMESTAMP - " + multiplier + " * INTERVAL '1 " + unit + "')"
	}
	panic(NewIllegalStateException("Database type is not supported for subtracting date " + g.databaseTypeResolver.DatabaseType().Name()))
}

func (g *DatabaseSpecificSQLGenerator) DateDiff(date1, date2 string) string {
	if g.databaseTypeResolver.IsMySQL() {
		return "DATEDIFF(" + date1 + ", " + date2 + ")"
	}
	if g.databaseTypeResolver.IsPostgreSQL() {
		return "EXTRACT(DAY FROM (" + date1 + "::TIMESTAMP - " + date2 + "::TIMESTAMP))"
	}
	panic(NewIllegalStateException("Database type is not supported for date diff " + g.databaseTypeResolver.DatabaseType().Name()))
}

func (g *DatabaseSpecificSQLGenerator) CastChar(sql string) string {
	if g.databaseTypeResolver.IsMySQL() {
		return "CAST(" + sql + " AS CHAR) COLLATE utf8mb4_unicode_ci"
	}
	if g.databaseTypeResolver.IsPostgreSQL() {
		// ::CHAR is CHAR(1) on PostgreSQL and silently truncates to one character
		return sql + "::VARCHAR"
	}
	panic(NewIllegalStateException("Database type is not supported for casting to character " + g.databaseTypeResolver.DatabaseType().Name()))
}

func (g *DatabaseSpecificSQLGenerator) CastInteger(sql string) string {
	if g.databaseTypeResolver.IsMySQL() {
		return "CAST(" + sql + " AS SIGNED INTEGER)"
	}
	if g.databaseTypeResolver.IsPostgreSQL() {
		return sql + "::INTEGER"
	}
	panic(NewIllegalStateException("Database type is not supported for casting to bigint " + g.databaseTypeResolver.DatabaseType().Name()))
}

func (g *DatabaseSpecificSQLGenerator) CurrentSchema() string {
	if g.databaseTypeResolver.IsMySQL() {
		return "SCHEMA()"
	}
	if g.databaseTypeResolver.IsPostgreSQL() {
		return "CURRENT_SCHEMA()"
	}
	panic(NewIllegalStateException("Database type is not supported for current schema " + g.databaseTypeResolver.DatabaseType().Name()))
}

func (g *DatabaseSpecificSQLGenerator) CastJSON(sql string) string {
	if g.databaseTypeResolver.IsMySQL() {
		return sql
	}
	if g.databaseTypeResolver.IsPostgreSQL() {
		return sql + " ::json"
	}
	panic(NewIllegalStateException("Database type is not supported for casting to json " + g.databaseTypeResolver.DatabaseType().Name()))
}

func (g *DatabaseSpecificSQLGenerator) Alias(field, alias string) string {
	if alias == "" {
		return field
	}
	return alias + "." + field
}

func (g *DatabaseSpecificSQLGenerator) BuildSelect(fields []string, alias string, embedded bool) string {
	if len(fields) == 0 {
		return ""
	}
	selectPrefix := ""
	if !embedded {
		selectPrefix = "SELECT "
	}
	quoted := make([]string, 0, len(fields))
	for _, field := range fields {
		quoted = append(quoted, g.Alias(g.Escape(field), alias))
	}
	return selectPrefix + strings.Join(quoted, ", ")
}

func (g *DatabaseSpecificSQLGenerator) BuildFrom(definition, alias string, embedded bool) string {
	from := ""
	if !embedded {
		from = "FROM "
	}
	aliasPart := ""
	if alias != "" {
		aliasPart = " " + alias
	}
	return from + g.Escape(definition) + aliasPart
}

func (g *DatabaseSpecificSQLGenerator) BuildJoin(definition, alias, fkCol, refAlias, refCol, joinType string) string {
	join := "JOIN"
	if joinType != "" {
		join = joinType + " JOIN"
	}
	aliasPart := ""
	if alias != "" {
		aliasPart = " " + alias
	}
	return join + " " + g.Escape(definition) + aliasPart + " ON " +
		g.Alias(g.Escape(fkCol), alias) + " = " + g.Alias(g.Escape(refCol), refAlias)
}

func (g *DatabaseSpecificSQLGenerator) BuildOrderBy(orders []*SortOrder, alias string, embedded bool) string {
	if len(orders) == 0 {
		return ""
	}
	orderBy := ""
	if !embedded {
		orderBy = "ORDER BY "
	}
	parts := make([]string, 0, len(orders))
	for _, order := range orders {
		parts = append(parts, g.Alias(g.Escape(order.Property), alias)+" "+order.Direction)
	}
	return orderBy + strings.Join(parts, ", ")
}

func (g *DatabaseSpecificSQLGenerator) BuildInsert(definition string, fields []string, headers map[string]*ResultsetColumnHeaderData) string {
	if len(fields) == 0 {
		return ""
	}
	columns := make([]string, 0, len(fields))
	placeholders := make([]string, 0, len(fields))
	for _, field := range fields {
		columns = append(columns, g.Escape(field))
		placeholders = append(placeholders, g.decoratePlaceHolder(headers, field, "?"))
	}
	return "INSERT INTO " + g.Escape(definition) + "(" + strings.Join(columns, ", ") + ") VALUES (" + strings.Join(placeholders, ", ") + ")"
}

func (g *DatabaseSpecificSQLGenerator) BuildUpdate(definition string, fields []string, headers map[string]*ResultsetColumnHeaderData) string {
	if len(fields) == 0 {
		return ""
	}
	parts := make([]string, 0, len(fields))
	for _, field := range fields {
		parts = append(parts, g.Escape(field)+" = "+g.decoratePlaceHolder(headers, field, "?"))
	}
	return "UPDATE " + g.Escape(definition) + " SET " + strings.Join(parts, ", ")
}

func (g *DatabaseSpecificSQLGenerator) decoratePlaceHolder(headers map[string]*ResultsetColumnHeaderData, field, placeHolder string) string {
	dialect := g.GetDialect()
	if dialect.IsPostgres() {
		header := headers[field]
		if header != nil {
			columnType := header.ColumnType
			if columnType.IsJSONType() {
				return placeHolder + "::" + columnType.GetJdbcName(*dialect)
			}
		}
	}
	return placeHolder
}

func (g *DatabaseSpecificSQLGenerator) FetchPK(keyHolder *GeneratedKeyHolder) *int64 {
	switch *g.GetDialect() {
	case DatabaseTypePostgreSQL:
		if id, ok := keyHolder.Keys["id"].(int64); ok {
			return &id
		}
	case DatabaseTypeMySQL:
		// Mariadb
		if generatedKey, ok := keyHolder.Keys["insert_id"].(*big.Int); ok && generatedKey != nil {
			v := generatedKey.Int64()
			return &v
		}
		// Mysql
		if generatedKey, ok := keyHolder.Keys["GENERATED_KEY"].(*big.Int); ok && generatedKey != nil {
			v := generatedKey.Int64()
			return &v
		}
	}
	return nil
}

func (g *DatabaseSpecificSQLGenerator) IncrementDateByOneDay(dateColumn string) string {
	switch *g.GetDialect() {
	case DatabaseTypePostgreSQL:
		return " " + dateColumn + "+1"
	case DatabaseTypeMySQL:
		return " DATE_ADD(" + dateColumn + ", INTERVAL 1 DAY) "
	}
	return ""
}

// In builds a SQL fragment for filtering a column by a list of IDs in a
// dialect-specific way.
//
// For PostgreSQL: returns a fragment using `= ANY (?)`, where the single `?` is
// bound to a SQL array (avoiding the PostgreSQL limit of 65,535 bind parameters,
// since all IDs are passed as one array parameter).
// For MySQL: returns a fragment using `IN (?, ?, ...)`, expanding placeholders to
// match the number of IDs (MySQL does not support array parameters, so each ID
// must be bound as an individual parameter).
func (g *DatabaseSpecificSQLGenerator) In(column string, ids []int64) string {
	switch *g.GetDialect() {
	case DatabaseTypePostgreSQL:
		return column + " = ANY (?)"
	case DatabaseTypeMySQL:
		inSQL := strings.Join(nCopies(len(ids), "?"), ",")
		return column + " IN (" + inSQL + ")"
	}
	return ""
}

// InParametersFor provides the bind parameter values corresponding to the SQL
// fragment generated by In(String, List).
//
// For PostgreSQL: returns a single-element array containing a SQL array of type
// bigint[] (to bind to the single `?` placeholder in the `= ANY (?)` fragment).
// For MySQL: returns the individual ID values (one per placeholder).
func (g *DatabaseSpecificSQLGenerator) InParametersFor(ids []int64) []interface{} {
	switch *g.GetDialect() {
	case DatabaseTypePostgreSQL:
		con, err := dataSourceUtilsGetConnection(g.dataSource)
		if err != nil {
			panic(err)
		}
		defer dataSourceUtilsReleaseConnection(con, g.dataSource)
		sqlArray, err := con.CreateArrayOf("bigint", ids)
		if err != nil {
			panic(err)
		}
		return []interface{}{sqlArray}
	case DatabaseTypeMySQL:
		result := make([]interface{}, len(ids))
		for i, id := range ids {
			result[i] = id
		}
		return result
	}
	return nil
}
