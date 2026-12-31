// Source: fineract-account-transfer/src/main/java/org/apache/fineract/portfolio/account/jobs/executestandinginstructions/StandingInstructionPartitioner.java
package executestandinginstructions

import (
	"fmt"
	"log"

	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/data"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/domain"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/service"
)

// PropertyService provides partition/chunk sizing for batch jobs.
type PropertyService interface {
	GetPartitionSize(jobName string) int
	GetChunkSize(jobName string) int
	GetPollIntervalMs(jobName string) int64
}

// ExecutionContext carries partition bounds between manager and worker steps.
type ExecutionContext struct {
	MinAccountKey int64
	MaxAccountKey int64
	PartitionKey  string
}

// StandingInstructionPartitioner mirrors
// org.apache.fineract.portfolio.account.jobs.executestandinginstructions.StandingInstructionPartitioner.
type StandingInstructionPartitioner struct {
	propertyService                PropertyService
	standingInstructionReadService service.StandingInstructionReadService
}

// NewStandingInstructionPartitioner constructs a partitioner.
func NewStandingInstructionPartitioner(
	propertyService PropertyService,
	standingInstructionReadService service.StandingInstructionReadService,
) *StandingInstructionPartitioner {
	return &StandingInstructionPartitioner{
		propertyService:                propertyService,
		standingInstructionReadService: standingInstructionReadService,
	}
}

// Partition splits due standing instructions into partitions of distinct source accounts.
func (p *StandingInstructionPartitioner) Partition(_ int) (map[string]ExecutionContext, error) {
	partitionSize := p.propertyService.GetPartitionSize(JobName)
	partitions, err := p.standingInstructionReadService.RetrieveDuePartitions(domain.StandingInstructionStatusActive.Value(), partitionSize)
	if err != nil {
		return nil, err
	}
	if len(partitions) == 0 {
		log.Printf("info: No standing instruction is due today")
		zero := int64(0)
		partitions = []data.StandingInstructionPartition{{
			MinAccountKey:    &zero,
			MaxAccountKey:    &zero,
			PageNumber:       &zero,
			InstructionCount: &zero,
		}}
	}
	var total int64
	result := make(map[string]ExecutionContext, len(partitions))
	for _, part := range partitions {
		var pageNum, minKey, maxKey int64
		if part.PageNumber != nil {
			pageNum = *part.PageNumber
		}
		if part.MinAccountKey != nil {
			minKey = *part.MinAccountKey
		}
		if part.MaxAccountKey != nil {
			maxKey = *part.MaxAccountKey
		}
		if part.InstructionCount != nil {
			total += *part.InstructionCount
		}
		key := fmt.Sprintf("%s%d", PartitionPrefix, pageNum)
		result[key] = ExecutionContext{
			MinAccountKey: minKey,
			MaxAccountKey: maxKey,
			PartitionKey:  key,
		}
	}
	log.Printf("info: %d standing instructions are due, split into %d partitions of at most %d source accounts", total, len(partitions), partitionSize)
	return result, nil
}
