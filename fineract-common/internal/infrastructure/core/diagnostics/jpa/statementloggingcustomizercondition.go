package jpa

// StatementLoggingCustomizerCondition matches when SQL statement logging is
// enabled.
type StatementLoggingCustomizerCondition struct {
	properties *FineractProperties
}

func NewStatementLoggingCustomizerCondition(properties *FineractProperties) *StatementLoggingCustomizerCondition {
	return &StatementLoggingCustomizerCondition{properties: properties}
}

func (c *StatementLoggingCustomizerCondition) Matches() bool {
	return c.properties.JPA.StatementLoggingEnabled
}
