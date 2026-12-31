package database

import "strings"

// SQLOperator represents a SQL comparison operator.
type SQLOperator struct {
	symbol     string
	paramCount int
}

var (
	SQLOperatorEQ    = SQLOperator{symbol: "=", paramCount: 1}
	SQLOperatorNEQ   = SQLOperator{symbol: "<>", paramCount: 1}
	SQLOperatorGTE   = SQLOperator{symbol: ">=", paramCount: 1}
	SQLOperatorLTE   = SQLOperator{symbol: "<=", paramCount: 1}
	SQLOperatorGT    = SQLOperator{symbol: ">", paramCount: 1}
	SQLOperatorLT    = SQLOperator{symbol: "<", paramCount: 1}
	SQLOperatorLike  = SQLOperator{symbol: "LIKE", paramCount: 1}
	SQLOperatorNLike = SQLOperator{symbol: "NOT LIKE", paramCount: 1}
	SQLOperatorBTW   = SQLOperator{symbol: "BETWEEN", paramCount: 2}
	SQLOperatorNBTW  = SQLOperator{symbol: "NOT BETWEEN", paramCount: 2}
	SQLOperatorIN    = SQLOperator{symbol: "IN", paramCount: -1}
	SQLOperatorNIN   = SQLOperator{symbol: "NOT IN", paramCount: -1}
	SQLOperatorNULL  = SQLOperator{symbol: "IS NULL", paramCount: 0}
	SQLOperatorNNULL = SQLOperator{symbol: "IS NOT NULL", paramCount: 0}
)

func (o SQLOperator) GetSymbol() string {
	return o.symbol
}

func (o SQLOperator) GetParamCount() int {
	return o.paramCount
}

func (o SQLOperator) IsDefault() bool {
	return o == SQLOperatorGetDefault()
}

func SQLOperatorGetDefault() SQLOperator {
	return SQLOperatorEQ
}

func (o SQLOperator) IsListType() bool {
	return o.paramCount < 0
}

func (o SQLOperator) FormatSQL(sqlGenerator *DatabaseSpecificSQLGenerator, columnType *JdbcJavaType, definition, alias string, values []string) string {
	return o.formatSQL(sqlGenerator, columnType, definition, alias, values...)
}

func (o SQLOperator) formatSQL(sqlGenerator *DatabaseSpecificSQLGenerator, columnType *JdbcJavaType, definition, alias string, values ...string) string {
	o.ValidateValues(values...)
	return o.formatImpl(sqlGenerator, columnType, sqlGenerator.Alias(sqlGenerator.Escape(definition), alias), values...)
}

func (o SQLOperator) formatImpl(sqlGenerator *DatabaseSpecificSQLGenerator, columnType *JdbcJavaType, definition string, values ...string) string {
	if o.paramCount == 0 {
		return definition + " " + o.symbol
	}
	return definition + " " + o.symbol + " " + sqlGenerator.FormatValue(columnType, values[0])
}

func (o SQLOperator) FormatNamedParam(sqlGenerator *DatabaseSpecificSQLGenerator, definition string, paramCount int, alias string) (string, error) {
	if err := o.validateParamCount(paramCount); err != nil {
		return "", err
	}
	if paramCount > 1 {
		return "", NewPlatformServiceUnavailableException("error.msg.database.operator.named.invalid",
			"Named parameter is not allowed on "+o.String())
	}
	return sqlGenerator.Alias(sqlGenerator.Escape(definition), alias) + " " + o.symbol + " :" + definition, nil
}

func (o SQLOperator) FormatPlaceholder(sqlGenerator *DatabaseSpecificSQLGenerator, definition string, paramCount int, alias string) (string, error) {
	return o.FormatPlaceholderWithPlaceholder(sqlGenerator, definition, paramCount, alias, "?")
}

func (o SQLOperator) FormatPlaceholderWithPlaceholder(sqlGenerator *DatabaseSpecificSQLGenerator, definition string, paramCount int, alias, placeholder string) (string, error) {
	if err := o.validateParamCount(paramCount); err != nil {
		return "", err
	}
	return o.formatPlaceholderImpl(sqlGenerator.Alias(sqlGenerator.Escape(definition), alias), paramCount, placeholder), nil
}

func (o SQLOperator) formatPlaceholderImpl(definition string, paramCount int, placeholder string) string {
	if o.paramCount == 0 {
		return definition + " " + o.symbol
	}
	return definition + " " + o.symbol + " " + placeholder
}

func (o SQLOperator) ValidateValues(values ...string) error {
	return o.validateParamCount(len(values))
}

func (o SQLOperator) ValidateValuesList(values []interface{}) error {
	return o.validateParamCount(len(values))
}

func (o SQLOperator) validateParamCount(paramCount int) error {
	if (o.paramCount < 0 && paramCount < -o.paramCount) || (o.paramCount >= 0 && paramCount != o.paramCount) {
		return NewPlatformServiceUnavailableException("error.msg.database.operator.invalid",
			"Number of parameters "+itoa(paramCount)+" must be "+itoa(abs(o.paramCount))+" on "+o.String())
	}
	return nil
}

func SQLOperatorForName(name string) SQLOperator {
	if name == "" {
		return SQLOperatorGetDefault()
	}
	switch strings.ToUpper(name) {
	case "EQ":
		return SQLOperatorEQ
	case "NEQ":
		return SQLOperatorNEQ
	case "GTE":
		return SQLOperatorGTE
	case "LTE":
		return SQLOperatorLTE
	case "GT":
		return SQLOperatorGT
	case "LT":
		return SQLOperatorLT
	case "LIKE":
		return SQLOperatorLike
	case "NLIKE":
		return SQLOperatorNLike
	case "BTW":
		return SQLOperatorBTW
	case "NBTW":
		return SQLOperatorNBTW
	case "IN":
		return SQLOperatorIN
	case "NIN":
		return SQLOperatorNIN
	case "NULL":
		return SQLOperatorNULL
	case "NNULL":
		return SQLOperatorNNULL
	default:
		panic("Unknown SQLOperator: " + name)
	}
}
