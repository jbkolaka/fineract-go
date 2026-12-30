package portfolio

import (
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
)

// TransactionEntryType represents the type of a transaction entry.
type TransactionEntryType struct {
	value       int
	code        string
	description string
}

var (
	TransactionEntryTypeCredit = TransactionEntryType{value: 1, code: "transactionEntryType.credit", description: "Credit transaction"}
	TransactionEntryTypeDebit  = TransactionEntryType{value: 2, code: "transactionEntryType.debit", description: "Debit transaction"}
)

func (t TransactionEntryType) Value() int {
	return t.value
}

func (t TransactionEntryType) Code() string {
	return t.code
}

func (t TransactionEntryType) Description() string {
	return t.description
}

func (t TransactionEntryType) IsCredit() bool {
	return t == TransactionEntryTypeCredit
}

func (t TransactionEntryType) IsDebit() bool {
	return t == TransactionEntryTypeDebit
}

// Reversal returns the opposite entry type.
func (t TransactionEntryType) Reversal() TransactionEntryType {
	if t == TransactionEntryTypeCredit {
		return TransactionEntryTypeDebit
	}
	return TransactionEntryTypeCredit
}

// ToEnumOptionData converts to EnumOptionData, matching the Java method.
func (t TransactionEntryType) ToEnumOptionData() *data.EnumOptionData {
	return data.NewEnumOptionData(int64(t.value), t.code, t.description)
}

// ToStringEnumOptionData converts to StringEnumOptionData, matching the Java method.
func (t TransactionEntryType) ToStringEnumOptionData() *data.StringEnumOptionData {
	return data.NewStringEnumOptionData(t.name(), t.code, t.description)
}

// name returns the enum constant name, e.g. "CREDIT".
func (t TransactionEntryType) name() string {
	switch t {
	case TransactionEntryTypeCredit:
		return "CREDIT"
	case TransactionEntryTypeDebit:
		return "DEBIT"
	default:
		return ""
	}
}
