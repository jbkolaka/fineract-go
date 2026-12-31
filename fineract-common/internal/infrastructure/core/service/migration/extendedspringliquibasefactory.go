package migration

import (
	"database/sql"
)

type Environment interface {
	GetActiveProfiles() []string
}

type FineractLiquibaseProperties struct {
	SkipChangesets []string
}

type FineractProperties struct {
	Liquibase    *FineractLiquibaseProperties
	Mode         FineractModeProperties
	Tenant       FineractTenantProperties
	TaskExecutor FineractTaskExecutorProperties
}

type ExtendedSpringLiquibaseFactory struct {
	liquibaseProperties                   LiquibaseProperties
	environment                           Environment
	databaseAwareMigrationContextProvider *DatabaseAwareMigrationContextProvider
	fineractProperties                    FineractProperties
}

func NewExtendedSpringLiquibaseFactory(
	liquibaseProperties LiquibaseProperties,
	environment Environment,
	databaseAwareMigrationContextProvider *DatabaseAwareMigrationContextProvider,
	fineractProperties FineractProperties,
) *ExtendedSpringLiquibaseFactory {
	return &ExtendedSpringLiquibaseFactory{
		liquibaseProperties:                   liquibaseProperties,
		environment:                           environment,
		databaseAwareMigrationContextProvider: databaseAwareMigrationContextProvider,
		fineractProperties:                    fineractProperties,
	}
}

func (f *ExtendedSpringLiquibaseFactory) Create(dataSource *sql.DB, contexts ...string) (*ExtendedSpringLiquibase, error) {
	databaseContext, err := f.databaseAwareMigrationContextProvider.Provide()
	if err != nil {
		return nil, err
	}

	return NewExtendedSpringLiquibaseBuilder(f.liquibaseProperties).
		WithDataSource(dataSource).
		WithContexts(contexts...).
		WithContexts(f.environment.GetActiveProfiles()...).
		WithContext(databaseContext).
		WithSkippedChangeSets(f.getSkippedChangeSets()).
		Build()
}

func (f *ExtendedSpringLiquibaseFactory) getSkippedChangeSets() []string {
	if f.fineractProperties.Liquibase == nil {
		return nil
	}
	return f.fineractProperties.Liquibase.SkipChangesets
}
