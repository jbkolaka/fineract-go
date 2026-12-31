package condition

import (
	"log"

	finconfig "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/config"
)

// FineractExternalEventConfigCondition validates the external event partition
// size configuration.
type FineractExternalEventConfigCondition struct {
	properties *finconfig.FineractProperties
}

func NewFineractExternalEventConfigCondition(properties *finconfig.FineractProperties) *FineractExternalEventConfigCondition {
	return &FineractExternalEventConfigCondition{properties: properties}
}

func (c *FineractExternalEventConfigCondition) Matches() bool {
	partitionSize := 0
	if c.properties != nil && c.properties.Events != nil && c.properties.Events.External != nil {
		partitionSize = c.properties.Events.External.PartitionSize
	}
	conditionFails := false
	if partitionSize > 25000 {
		conditionFails = true
		log.Printf("error: The partition size for external event partitions cannot be bigger than 25000.")
	} else if partitionSize < 1 {
		conditionFails = true
		log.Printf("error: The partition size for external event partitions must be positive.")
	}
	return conditionFails
}
