package database

// DatabaseType represents the supported database types.
type DatabaseType struct {
	name string
}

var (
	DatabaseTypeMySQL      = DatabaseType{name: "MYSQL"}
	DatabaseTypePostgreSQL = DatabaseType{name: "POSTGRESQL"}
)

func (t DatabaseType) Name() string   { return t.name }
func (t DatabaseType) String() string { return t.name }

func (t DatabaseType) IsMySQL() bool {
	return t == DatabaseTypeMySQL
}

func (t DatabaseType) IsPostgres() bool {
	return t == DatabaseTypePostgreSQL
}
