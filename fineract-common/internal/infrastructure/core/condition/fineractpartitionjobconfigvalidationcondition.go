package condition

import (
	"log"

	finconfig "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/config"
)

// FineractPartitionJobConfigValidationCondition validates the partitioned job
// configuration.
type FineractPartitionJobConfigValidationCondition struct {
	partitionedJobProperties *finconfig.FineractPartitionedJob
}

func NewFineractPartitionJobConfigValidationCondition(
	partitionedJobProperties *finconfig.FineractPartitionedJob,
) *FineractPartitionJobConfigValidationCondition {
	return &FineractPartitionJobConfigValidationCondition{partitionedJobProperties: partitionedJobProperties}
}

func intValue(v *int) int {
	if v == nil {
		return 0
	}
	return *v
}

func (c *FineractPartitionJobConfigValidationCondition) Matches() bool {
	if c.partitionedJobProperties == nil {
		return false
	}
	invalidConfigs := make([]*finconfig.PartitionedJobProperty, 0)
	for _, job := range c.partitionedJobProperties.PartitionedJobProperties {
		if job == nil {
			continue
		}
		if !(intValue(job.PartitionSize) > 0 && intValue(job.ChunkSize) > 0) {
			invalidConfigs = append(invalidConfigs, job)
		}
	}
	if len(invalidConfigs) > 0 {
		for _, invalidConfig := range invalidConfigs {
			log.Printf("error: %s partitioned job is not configured properly. Partition size and chunk size must both be greater than 0",
				invalidConfig.JobName)
		}
	}
	return len(invalidConfigs) > 0
}
