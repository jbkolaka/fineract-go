package exception

import (
	"fmt"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

func futureDate() error {
	return &core.PlatformDomainRuleException{
		GlobalisationMessageCode: "error.msg.glJournalEntry.invalid.future.date",
		DefaultUserMessage:       "The journal entry cannot be made for a future date",
	}
}

func accountingClosed(date string) error {
	return &core.PlatformDomainRuleException{
		GlobalisationMessageCode: "error.msg.glJournalEntry.invalid.accounting.closed",
		DefaultUserMessage:       "Journal entry cannot be made prior to last account closing date for the branch",
		Args:                     []any{date, nil, nil},
	}
}

func noDebitsOrCredits() error {
	return &core.PlatformDomainRuleException{
		GlobalisationMessageCode: "error.msg.glJournalEntry.invalid.no.debits.or.credits",
		DefaultUserMessage:       "Journal Entry must have at least one Debit and one Credit",
	}
}

func sumMismatch() error {
	return &core.PlatformDomainRuleException{
		GlobalisationMessageCode: "error.msg.glJournalEntry.invalid.mismatch.debits.credits",
		DefaultUserMessage:       "Sum of All Debits must equal the sum of all Credits for a Journal Entry",
	}
}

func emptyAccountOrAmount() error {
	return &core.PlatformDomainRuleException{
		GlobalisationMessageCode: "error.msg.glJournalEntry.invalid.empty.account.or.amount",
		DefaultUserMessage:       "Both account and amount must be specified for all Debits and Credits",
	}
}

func glAccountDisabled(name, glCode string) error {
	return &core.PlatformDomainRuleException{
		GlobalisationMessageCode: "error.msg.glJournalEntry.invalid.account.disabled",
		DefaultUserMessage:       "Target account has been disabled",
		Args:                     []any{nil, name, glCode},
	}
}

func manualEntriesNotPermitted(name, glCode string) error {
	return &core.PlatformDomainRuleException{
		GlobalisationMessageCode: "error.msg.glJournalEntry.invalid.account.manual.adjustments.not.permitted",
		DefaultUserMessage:       "Target account does not allow manual adjustments",
		Args:                     []any{nil, name, glCode},
	}
}

func invalidDebitOrCreditAccounts() error {
	return &core.PlatformDomainRuleException{
		GlobalisationMessageCode: "error.msg.glJournalEntry.invalid.debit.or.credit.accounts",
		DefaultUserMessage:       "Invalid debit or credit accounts are passed",
	}
}

func debitCreditSameAccount() error {
	return &core.PlatformDomainRuleException{
		GlobalisationMessageCode: "error.msg.glJournalEntry.invalid.debit.credit.same.account",
		DefaultUserMessage:       "Debit and credit account cannot be the same",
	}
}

func invalidCredits() error {
	return &core.PlatformDomainRuleException{
		GlobalisationMessageCode: "error.msg.glJournalEntry.invalid.credits",
		DefaultUserMessage:       "Invalid Credits.",
	}
}

func invalidDebits() error {
	return &core.PlatformDomainRuleException{
		GlobalisationMessageCode: "error.msg.glJournalEntry.invalid.debits",
		DefaultUserMessage:       "Invalid Debits",
	}
}

func FutureDate() error                           { return futureDate() }
func AccountingClosed(date string) error          { return accountingClosed(date) }
func NoDebitsOrCredits() error                    { return noDebitsOrCredits() }
func SumMismatch() error                          { return sumMismatch() }
func EmptyAccountOrAmount() error                 { return emptyAccountOrAmount() }
func GLAccountDisabled(name, glCode string) error { return glAccountDisabled(name, glCode) }
func ManualEntriesNotPermitted(name, glCode string) error {
	return manualEntriesNotPermitted(name, glCode)
}
func InvalidDebitOrCreditAccounts() error { return invalidDebitOrCreditAccounts() }
func DebitCreditSameAccount() error       { return debitCreditSameAccount() }
func InvalidCredits() error               { return invalidCredits() }
func InvalidDebits() error                { return invalidDebits() }

func NotFoundByID(id int64) error {
	return &core.ResourceNotFoundException{
		GlobalisationMessageCode: "error.msg.journalEntries.id.invalid",
		DefaultUserMessage:       fmt.Sprintf("Journal Entry with entry Id %d does not exist ", id),
		Args:                     []any{id},
	}
}

func NotFoundByTransactionID(transactionID string) error {
	return &core.ResourceNotFoundException{
		GlobalisationMessageCode: "error.msg.journalEntries.transactionId.invalid",
		DefaultUserMessage:       "Journal Entries with transaction Identifier " + transactionID + " does not exist or are not system generated/reversible ",
		Args:                     []any{transactionID},
	}
}

func OfficeNotFound(id int64) error {
	return &core.ResourceNotFoundException{
		GlobalisationMessageCode: "error.msg.office.id.invalid",
		DefaultUserMessage:       fmt.Sprintf("Office with identifier %d does not exist", id),
		Args:                     []any{id},
	}
}

func CurrencyNotFound(code string) error {
	return &core.ResourceNotFoundException{
		GlobalisationMessageCode: "error.msg.currency.currencyCode.invalid",
		DefaultUserMessage:       "Currency with identifier " + code + " does not exist",
		Args:                     []any{code},
	}
}

func PaymentTypeNotFound(id int64) error {
	return &core.ResourceNotFoundException{
		GlobalisationMessageCode: "error.msg.payment.type.invalid",
		DefaultUserMessage:       fmt.Sprintf("PaymentType with %d does not exist", id),
		Args:                     []any{id},
	}
}

func GLAccountNotFound(id int64) error {
	return &core.ResourceNotFoundException{
		GlobalisationMessageCode: "error.msg.glaccount.id.invalid",
		DefaultUserMessage:       fmt.Sprintf("General Ledger account with identifier %d does not exist ", id),
		Args:                     []any{id},
	}
}
