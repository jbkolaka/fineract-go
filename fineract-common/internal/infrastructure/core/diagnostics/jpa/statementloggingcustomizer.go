package jpa

// StatementLoggingCustomizer enables SQL statement logging.
//
// In Java this is a @Component with @Conditional(StatementLoggingCustomizerCondition.class).
// Go has no conditional bean annotations — only register this customizer when
// the StatementLoggingCustomizerCondition matches (fineract.jpa.statementLoggingEnabled).
type StatementLoggingCustomizer struct{}

func NewStatementLoggingCustomizer() *StatementLoggingCustomizer {
	return &StatementLoggingCustomizer{}
}

var _ EntityManagerFactoryCustomizer = (*StatementLoggingCustomizer)(nil)

func (c *StatementLoggingCustomizer) AdditionalPackagesToScan() []string { return nil }
func (c *StatementLoggingCustomizer) AdditionalPersistenceUnitPostProcessors() []PersistenceUnitPostProcessor { return nil }


func (c *StatementLoggingCustomizer) AdditionalVendorProperties() map[string]interface{} {
	return map[string]interface{}{
		"eclipselink.logging.level.sql":            SessionLogFineLabel,
		PersistenceUnitPropertiesLoggingParameters: "true",
	}
}
