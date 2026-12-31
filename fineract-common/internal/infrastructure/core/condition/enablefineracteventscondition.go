package condition

import instancemodeapi "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/instancemode/api"

// EnableFineractEventsCondition determines whether Fineract events are enabled.
type EnableFineractEventsCondition struct {
	environment Environment
}

func NewEnableFineractEventsCondition(environment Environment) *EnableFineractEventsCondition {
	return &EnableFineractEventsCondition{environment: environment}
}

func (c *EnableFineractEventsCondition) Matches() bool {
	isReadModeEnabled := c.environment.GetBool(instancemodeapi.FineractModeReadEnableProperty, true)
	isWriteModeEnabled := c.environment.GetBool(instancemodeapi.FineractModeWriteEnableProperty, true)
	isBatchModeEnabled := c.environment.GetBool(instancemodeapi.FineractModeBatchEnableProperty, true)
	return !isReadModeEnabled && (isWriteModeEnabled || isBatchModeEnabled)
}
