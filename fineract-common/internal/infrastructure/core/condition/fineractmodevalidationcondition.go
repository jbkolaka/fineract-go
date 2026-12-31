package condition

import "log"

// FineractModeValidationCondition validates that at least one Fineract mode is
// enabled.
type FineractModeValidationCondition struct {
	environment Environment
}

func NewFineractModeValidationCondition(environment Environment) *FineractModeValidationCondition {
	return &FineractModeValidationCondition{environment: environment}
}

func (c *FineractModeValidationCondition) Matches() bool {
	isReadModeEnabled := c.environment.GetBool("fineract.mode.read-enabled", true)
	isWriteModeEnabled := c.environment.GetBool("fineract.mode.write-enabled", true)
	isBatchManagerModeEnabled := c.environment.GetBool("fineract.mode.batch-manager-enabled", true)
	isBatchWorkerModeEnabled := c.environment.GetBool("fineract.mode.batch-worker-enabled", true)
	isValidationFails := !isReadModeEnabled && !isWriteModeEnabled && !isBatchManagerModeEnabled && !isBatchWorkerModeEnabled
	if isValidationFails {
		log.Printf("error: The Fineract instance type is not configured properly. At least one of these environment variables should be true: FINERACT_MODE_READ_ENABLED, FINERACT_MODE_WRITE_ENABLED, FINERACT_MODE_BATCH_ENABLED")
	}
	return isValidationFails
}
