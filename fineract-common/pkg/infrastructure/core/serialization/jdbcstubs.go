package serialization

import database "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/service/database"

type JdbcJavaType = database.JdbcJavaType

var (
	jdbcJavaTypeVarchar   = &database.JdbcJavaType{}
	jdbcJavaTypeInteger   = &database.JdbcJavaType{}
	jdbcJavaTypeBoolean   = &database.JdbcJavaType{}
	jdbcJavaTypeDecimal   = &database.JdbcJavaType{}
	jdbcJavaTypeDate      = &database.JdbcJavaType{}
	jdbcJavaTypeDateTime  = &database.JdbcJavaType{}
	jdbcJavaTypeTimestamp = &database.JdbcJavaType{}
	jdbcJavaTypeText      = &database.JdbcJavaType{}
	jdbcJavaTypeJSON      = &database.JdbcJavaType{}
)
