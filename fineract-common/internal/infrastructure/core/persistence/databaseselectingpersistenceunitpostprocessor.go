package persistence

// DatabaseSelectingPersistenceUnitPostProcessor selects the EclipseLink target
// database from the configured database type.
//
// In Java this is a JPA PersistenceUnitPostProcessor that reads the
// DatabaseTypeResolver's database type and sets the EclipseLink
// TARGET_DATABASE persistence-unit property. Go has no JPA persistence unit
// post-processor — the Go equivalent is the ORM/schema setup: configuring the
// dialect/driver for the target database (e.g. GORM's postgres/mysql dialector,
// or a migration tool's database type flag).
type DatabaseSelectingPersistenceUnitPostProcessor struct {
	databaseTypeResolver *DatabaseTypeResolver
}

var targetDatabaseMap = map[DatabaseType]string{
	DatabaseTypeMySQL:      "MySQL",
	DatabaseTypePostgreSQL: "PostgreSQL",
}

func NewDatabaseSelectingPersistenceUnitPostProcessor(databaseTypeResolver *DatabaseTypeResolver) *DatabaseSelectingPersistenceUnitPostProcessor {
	return &DatabaseSelectingPersistenceUnitPostProcessor{databaseTypeResolver: databaseTypeResolver}
}

// PostProcessPersistenceUnitInfo sets the target database property on the
// persistence unit.
func (p *DatabaseSelectingPersistenceUnitPostProcessor) PostProcessPersistenceUnitInfo(pui PersistenceUnitInfo) {
	databaseType := p.databaseTypeResolver.DatabaseType()
	targetDatabase, ok := targetDatabaseMap[*databaseType]
	if !ok {
		panic("Unsupported database: " + databaseType.Name())
	}
	pui.AddProperty("eclipselink.target-database", targetDatabase)
}
