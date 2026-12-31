package condition

import instancemodeapi "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/instancemode/api"

// EnableFineractEventListenerCondition determines whether Fineract event
// listeners are enabled.
type EnableFineractEventListenerCondition struct {
	environment Environment
}

func NewEnableFineractEventListenerCondition(environment Environment) *EnableFineractEventListenerCondition {
	return &EnableFineractEventListenerCondition{environment: environment}
}

func (c *EnableFineractEventListenerCondition) Matches() bool {
	isReadModeEnabled := c.environment.GetBool(instancemodeapi.FineractModeReadEnableProperty, true)
	isWriteModeEnabled := c.environment.GetBool(instancemodeapi.FineractModeWriteEnableProperty, true)
	isBatchModeEnabled := c.environment.GetBool(instancemodeapi.FineractModeBatchEnableProperty, true)
	return (isReadModeEnabled && isBatchModeEnabled && isWriteModeEnabled) || // All mode
		(!isReadModeEnabled && !isBatchModeEnabled && isWriteModeEnabled) // Write mode
}
