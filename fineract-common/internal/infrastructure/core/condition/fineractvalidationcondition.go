package condition

// FineractValidationCondition aggregates the validation conditions. It matches
// when any of the nested validation conditions matches (ANY nested condition,
// like Spring's AnyNestedCondition).
type FineractValidationCondition struct {
	modeValidation                    *FineractModeValidationCondition
	partitionedJobValidation          *FineractPartitionJobConfigValidationCondition
	remoteJobMessageHandlerValidation *FineractRemoteJobMessageHandlerCondition
	externalEventConfigValidation     *FineractExternalEventConfigCondition
}

func NewFineractValidationCondition(
	modeValidation *FineractModeValidationCondition,
	partitionedJobValidation *FineractPartitionJobConfigValidationCondition,
	remoteJobMessageHandlerValidation *FineractRemoteJobMessageHandlerCondition,
	externalEventConfigValidation *FineractExternalEventConfigCondition,
) *FineractValidationCondition {
	return &FineractValidationCondition{
		modeValidation:                    modeValidation,
		partitionedJobValidation:          partitionedJobValidation,
		remoteJobMessageHandlerValidation: remoteJobMessageHandlerValidation,
		externalEventConfigValidation:     externalEventConfigValidation,
	}
}

func (c *FineractValidationCondition) Matches() bool {
	return c.modeValidation.Matches() ||
		c.partitionedJobValidation.Matches() ||
		c.remoteJobMessageHandlerValidation.Matches() ||
		c.externalEventConfigValidation.Matches()
}
