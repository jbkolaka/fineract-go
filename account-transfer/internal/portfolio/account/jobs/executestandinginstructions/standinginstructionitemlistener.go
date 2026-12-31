// Source: fineract-account-transfer/src/main/java/org/apache/fineract/portfolio/account/jobs/executestandinginstructions/StandingInstructionItemListener.java
package executestandinginstructions

import (
	"fmt"
	"log"

	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/data"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/service"
)

// StandingInstructionItemListener mirrors
// org.apache.fineract.portfolio.account.jobs.executestandinginstructions.StandingInstructionItemListener.
type StandingInstructionItemListener struct {
	standingInstructionExecutionService service.StandingInstructionExecutionService
}

// NewStandingInstructionItemListener constructs a listener.
func NewStandingInstructionItemListener(executionService service.StandingInstructionExecutionService) *StandingInstructionItemListener {
	return &StandingInstructionItemListener{standingInstructionExecutionService: executionService}
}

// OnSkipInRead logs a skipped read error.
func (l *StandingInstructionItemListener) OnSkipInRead(err error) {
	log.Printf("error: A page of due standing instructions was skipped: %v", err)
}

// OnSkipInProcess records a failure encountered while preparing an instruction.
func (l *StandingInstructionItemListener) OnSkipInProcess(instruction data.StandingInstructionData, err error) {
	l.recordSkip(instruction, err)
}

// OnSkipInWrite records a failure encountered while executing a transfer.
func (l *StandingInstructionItemListener) OnSkipInWrite(due data.DueStandingInstruction, err error) {
	l.recordSkip(due.Instruction, err)
}

func (l *StandingInstructionItemListener) recordSkip(instruction data.StandingInstructionData, failure error) {
	var instructionID, fromID, toID int64
	if instruction.ID != nil {
		instructionID = *instruction.ID
	}
	if instruction.FromAccount != nil && instruction.FromAccount.ID != nil {
		fromID = *instruction.FromAccount.ID
	}
	if instruction.ToAccount != nil && instruction.ToAccount.ID != nil {
		toID = *instruction.ToAccount.ID
	}
	errorLog := describeFailure(failure)
	log.Printf("error: Standing instruction %d (from %d to %d) failed: %s", instructionID, fromID, toID, errorLog)
	if err := l.standingInstructionExecutionService.RecordFailure(instructionID, errorLog); err != nil {
		log.Printf("error: Failed to record failure history for standing instruction %d: %v", instructionID, err)
	}
}

func describeFailure(err error) string {
	if err == nil {
		return "Exception while trasfering funds"
	}
	return fmt.Sprintf("Exception while trasfering funds %v", err)
}
