// Source: fineract-provider/src/main/java/org/apache/fineract/portfolio/account/jobs/executestandinginstructions/StandingInstructionItemWriter.java
package executestandinginstructions

import (
	"log"
	"math"

	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/data"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/domain"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/service"
)

// SavingsBalanceProvider resolves withdrawable balance and withdrawal fees for partial transfers.
type SavingsBalanceProvider interface {
	WithdrawableBalance(accountID int64) (float64, int, error)
	WithdrawalFee(accountID int64, amount float64) (float64, error)
}

// StandingInstructionItemWriter mirrors
// org.apache.fineract.portfolio.account.jobs.executestandinginstructions.StandingInstructionItemWriter.
type StandingInstructionItemWriter struct {
	standingInstructionExecutionService service.StandingInstructionExecutionService
	savingsBalanceProvider              SavingsBalanceProvider
}

// NewStandingInstructionItemWriter constructs a writer.
func NewStandingInstructionItemWriter(
	executionService service.StandingInstructionExecutionService,
	savingsBalanceProvider SavingsBalanceProvider,
) *StandingInstructionItemWriter {
	return &StandingInstructionItemWriter{
		standingInstructionExecutionService: executionService,
		savingsBalanceProvider:              savingsBalanceProvider,
	}
}

// Write executes each due standing instruction in chunk.
func (w *StandingInstructionItemWriter) Write(chunk []data.DueStandingInstruction) error {
	for _, due := range chunk {
		instr := due.Instruction
		amount := due.TransactionAmount
		status := domain.StandingInstructionHistoryStatusSuccess

		fromType := instr.FromAccountTypeEnum()
		if instr.AllowPartialTransfer && fromType != nil && *fromType == account.PortfolioAccountTypeSavings &&
			w.savingsBalanceProvider != nil && instr.FromAccount != nil && instr.FromAccount.ID != nil {
			coverable, err := w.coverableAmount(*instr.FromAccount.ID, amount)
			if err != nil {
				return err
			}
			if coverable > 0 && coverable < amount {
				amount = coverable
				status = domain.StandingInstructionHistoryStatusPartial
			}
		}

		var instructionID int64
		if instr.ID != nil {
			instructionID = *instr.ID
		}
		dto := accountTransferOf(due, amount)
		transferred, err := w.standingInstructionExecutionService.Execute(dto, instructionID, due.TransactionDate, amount, status)
		if err != nil {
			return err
		}
		var fromID int64
		if instr.FromAccount != nil && instr.FromAccount.ID != nil {
			fromID = *instr.FromAccount.ID
		}
		if transferred && status == domain.StandingInstructionHistoryStatusPartial {
			log.Printf("warn: Standing instruction %d transferred only %v of the %v due from savings account %d", instructionID, amount, due.TransactionAmount, fromID)
		} else if !transferred {
			log.Printf("info: Standing instruction %d had already run for %s, not transferred again", instructionID, due.TransactionDate.Format("2006-01-02"))
		}
	}
	return nil
}

func (w *StandingInstructionItemWriter) coverableAmount(accountID int64, amount float64) (float64, error) {
	withdrawable, digits, err := w.savingsBalanceProvider.WithdrawableBalance(accountID)
	if err != nil {
		return 0, err
	}
	feeOnAmount, err := w.savingsBalanceProvider.WithdrawalFee(accountID, amount)
	if err != nil {
		return 0, err
	}
	if amount+feeOnAmount <= withdrawable {
		return amount, nil
	}
	feeOnWithdrawable, err := w.savingsBalanceProvider.WithdrawalFee(accountID, withdrawable)
	if err != nil {
		return 0, err
	}
	scale := math.Pow10(digits)
	return math.Floor((withdrawable-feeOnWithdrawable)*scale) / scale, nil
}

func accountTransferOf(due data.DueStandingInstruction, amount float64) data.AccountTransferDTO {
	instr := due.Instruction
	txDate := due.TransactionDate
	amt := amount
	isRegular := true
	isException := false
	dto := data.AccountTransferDTO{
		TransactionDate:            &txDate,
		TransactionAmount:          &amt,
		Description:                instr.Name + " Standing instruction trasfer ",
		ToTransferType:             instr.ToTransferType(),
		IsRegularTransaction:       &isRegular,
		IsExceptionForBalanceCheck: &isException,
	}
	if instr.FromAccountType != nil {
		v := int(instr.FromAccountType.ID)
		dto.FromAccountType = &v
	}
	if instr.ToAccountType != nil {
		v := int(instr.ToAccountType.ID)
		dto.ToAccountType = &v
	}
	if instr.FromAccount != nil {
		dto.FromAccountID = instr.FromAccount.ID
	}
	if instr.ToAccount != nil {
		dto.ToAccountID = instr.ToAccount.ID
	}
	if tt := instr.TransferTypeEnum(); tt != nil {
		v := tt.Value()
		dto.TransferType = &v
	}
	return dto
}
