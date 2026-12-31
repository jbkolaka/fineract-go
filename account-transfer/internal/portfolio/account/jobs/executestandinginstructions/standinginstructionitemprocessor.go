// Source: fineract-account-transfer/src/main/java/org/apache/fineract/portfolio/account/jobs/executestandinginstructions/StandingInstructionItemProcessor.java
package executestandinginstructions

import (
	"time"

	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/data"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/service"
)

const (
	periodFreqDays   = 0
	periodFreqWeeks  = 1
	periodFreqMonths = 2
	periodFreqYears  = 3
)

// StandingInstructionItemProcessor mirrors
// org.apache.fineract.portfolio.account.jobs.executestandinginstructions.StandingInstructionItemProcessor.
type StandingInstructionItemProcessor struct {
	standingInstructionReadService service.StandingInstructionReadService
	businessDate                   func() time.Time
}

// NewStandingInstructionItemProcessor constructs a processor using readService and businessDate clock.
func NewStandingInstructionItemProcessor(
	readService service.StandingInstructionReadService,
	businessDate func() time.Time,
) *StandingInstructionItemProcessor {
	if businessDate == nil {
		businessDate = func() time.Time { return time.Now().UTC() }
	}
	return &StandingInstructionItemProcessor{
		standingInstructionReadService: readService,
		businessDate:                   businessDate,
	}
}

// Process decides whether an instruction is payable today and returns nil when it should be skipped.
func (p *StandingInstructionItemProcessor) Process(item data.StandingInstructionData) (*data.DueStandingInstruction, error) {
	txDate := dateOnly(p.businessDate())
	recType := item.RecurrenceTypeEnum()
	instType := item.InstructionTypeEnum()

	isDue := false
	if recType != nil && recType.IsPeriodicRecurrence() && item.ValidFrom != nil && item.RecurrenceInterval != nil && item.RecurrenceFrequency != nil {
		isDue = isDueOnDate(
			int(item.RecurrenceFrequency.ID),
			*item.RecurrenceInterval,
			dateOnly(*item.ValidFrom),
			item.RecurrenceOnDay(),
			item.RecurrenceOnMonth(),
			txDate,
		)
	}

	var amount float64
	if item.Amount != nil {
		amount = *item.Amount
	}

	toType := item.ToAccountTypeEnum()
	if toType != nil && *toType == account.PortfolioAccountTypeLoan &&
		((recType != nil && recType.IsDuesRecurrence()) || (isDue && instType != nil && instType.IsDuesAmoutTransfer())) &&
		item.ToAccount != nil && item.ToAccount.ID != nil {
		dues, err := p.standingInstructionReadService.RetriveLoanDuesData(*item.ToAccount.ID)
		if err != nil {
			return nil, err
		}
		if dues != nil {
			if instType != nil && instType.IsDuesAmoutTransfer() {
				amount = dues.TotalDueAmount
			}
			if recType != nil && recType.IsDuesRecurrence() {
				isDue = p.IsDueForTransfer(*dues)
			}
		}
	}

	if !isDue || amount <= 0 {
		return nil, nil
	}
	return &data.DueStandingInstruction{
		Instruction:       item,
		TransactionAmount: amount,
		TransactionDate:   txDate,
	}, nil
}

// IsDueForTransfer reports whether dues.DueDate is on or before the business date.
func (p *StandingInstructionItemProcessor) IsDueForTransfer(dues data.StandingInstructionDuesData) bool {
	if dues.DueDate.IsZero() {
		return false
	}
	return !dateOnly(dues.DueDate).After(dateOnly(p.businessDate()))
}

func isDueOnDate(freq, interval int, validFrom time.Time, onDay, onMonth int, date time.Time) bool {
	if interval <= 0 || date.Before(validFrom) {
		return false
	}
	switch freq {
	case periodFreqDays:
		days := int(date.Sub(validFrom).Hours() / 24)
		return days >= 0 && days%interval == 0
	case periodFreqWeeks:
		days := int(date.Sub(validFrom).Hours() / 24)
		return days >= 0 && days%(interval*7) == 0
	case periodFreqMonths, periodFreqYears:
		monthsPerPeriod := 1
		firstYear, firstMonth := validFrom.Year(), int(validFrom.Month())
		if freq == periodFreqYears {
			monthsPerPeriod = 12
			firstMonth = onMonth
		}
		if firstMonth < 1 || firstMonth > 12 {
			return false
		}
		firstDue := dueDateIn(firstYear, time.Month(firstMonth), onDay)
		if firstDue.Before(validFrom) {
			shifted := time.Date(firstYear, time.Month(firstMonth)+time.Month(monthsPerPeriod), 1, 0, 0, 0, 0, time.UTC)
			firstYear, firstMonth = shifted.Year(), int(shifted.Month())
		}
		monthsSinceFirst := (date.Year()-firstYear)*12 + int(date.Month()) - firstMonth
		if monthsSinceFirst < 0 || monthsSinceFirst%(interval*monthsPerPeriod) != 0 {
			return false
		}
		return dueDateIn(date.Year(), date.Month(), onDay).Equal(date)
	default:
		return false
	}
}

func dueDateIn(year int, month time.Month, day int) time.Time {
	lastDay := daysInMonth(year, month)
	d := day
	if d > lastDay {
		d = lastDay
	}
	if d < 1 {
		d = 1
	}
	return time.Date(year, month, d, 0, 0, 0, 0, time.UTC)
}

func daysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func dateOnly(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
