package domain

// AccountTransferRecurrenceType mirrors the Java enum.
type AccountTransferRecurrenceType int

const (
	AccountTransferRecurrenceTypeInvalid   AccountTransferRecurrenceType = 0
	AccountTransferRecurrenceTypePeriodic  AccountTransferRecurrenceType = 1
	AccountTransferRecurrenceTypeAsPerDues AccountTransferRecurrenceType = 2
)

func (a AccountTransferRecurrenceType) Value() int { return int(a) }

func (a AccountTransferRecurrenceType) Code() string {
	switch a {
	case AccountTransferRecurrenceTypePeriodic:
		return "accountTransferRecurrenceType.periodic"
	case AccountTransferRecurrenceTypeAsPerDues:
		return "accountTransferRecurrenceType.as.per.dues"
	default:
		return "accountTransferRecurrenceType.invalid"
	}
}

func AccountTransferRecurrenceTypeFromInt(v int) AccountTransferRecurrenceType {
	switch v {
	case 1:
		return AccountTransferRecurrenceTypePeriodic
	case 2:
		return AccountTransferRecurrenceTypeAsPerDues
	default:
		return AccountTransferRecurrenceTypeInvalid
	}
}

func (a AccountTransferRecurrenceType) IsPeriodicRecurrence() bool {
	return a == AccountTransferRecurrenceTypePeriodic
}

func (a AccountTransferRecurrenceType) IsDuesRecurrence() bool {
	return a == AccountTransferRecurrenceTypeAsPerDues
}
