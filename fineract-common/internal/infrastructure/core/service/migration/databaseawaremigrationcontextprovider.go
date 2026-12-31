package migration

import (
	"fmt"
)

type DatabaseType string

const (
	DatabaseTypeMySQL      DatabaseType = "MYSQL"
	DatabaseTypePostgreSQL DatabaseType = "POSTGRESQL"
)

type DatabaseTypeResolver interface {
	DatabaseType() DatabaseType
	IsPostgreSQL() bool
}

var contextMapping = map[DatabaseType]string{
	DatabaseTypeMySQL:      "mysql",
	DatabaseTypePostgreSQL: "postgresql",
}

type DatabaseAwareMigrationContextProvider struct {
	databaseTypeResolver DatabaseTypeResolver
}

func NewDatabaseAwareMigrationContextProvider(databaseTypeResolver DatabaseTypeResolver) *DatabaseAwareMigrationContextProvider {
	return &DatabaseAwareMigrationContextProvider{
		databaseTypeResolver: databaseTypeResolver,
	}
}

func (p *DatabaseAwareMigrationContextProvider) Provide() (string, error) {
	databaseType := p.databaseTypeResolver.DatabaseType()
	context, ok := contextMapping[databaseType]
	if !ok {
		return "", fmt.Errorf("database is not supported")
	}
	return context, nil
}
