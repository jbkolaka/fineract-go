package domain

import (
	"fmt"
	"time"
)

// AccountTransferStandingInstruction maps to the m_account_transfer_standing_instructions table.
type AccountTransferStandingInstruction struct {
	ID                       int64      `db:"id" json:"id"`
	AccountTransferDetailsID *int64     `db:"account_transfer_details_id" json:"accountTransferDetailsId,omitempty"`
	Name                     string     `db:"name" json:"name"`
	Priority                 *int       `db:"priority" json:"priority,omitempty"`
	InstructionType          *int       `db:"instruction_type" json:"instructionType,omitempty"`
	Status                   *int       `db:"status" json:"status,omitempty"`
	Amount                   *float64   `db:"amount" json:"amount,omitempty"`
	ValidFrom                *time.Time `db:"valid_from" json:"validFrom,omitempty"`
	ValidTill                *time.Time `db:"valid_till" json:"validTill,omitempty"`
	RecurrenceType           *int       `db:"recurrence_type" json:"recurrenceType,omitempty"`
	RecurrenceFrequency      *int       `db:"recurrence_frequency" json:"recurrenceFrequency,omitempty"`
	RecurrenceInterval       *int       `db:"recurrence_interval" json:"recurrenceInterval,omitempty"`
	RecurrenceOnDay          *int       `db:"recurrence_on_day" json:"recurrenceOnDay,omitempty"`
	RecurrenceOnMonth        *int       `db:"recurrence_on_month" json:"recurrenceOnMonth,omitempty"`
	LastRunDate              *time.Time `db:"last_run_date" json:"lastRunDate,omitempty"`
	AllowPartialTransfer     bool       `db:"allow_partial_transfer" json:"allowPartialTransfer"`

	// Optional preloaded association
	AccountTransferDetails *AccountTransferDetails `db:"-" json:"accountTransferDetails,omitempty"`
}

func NewAccountTransferStandingInstruction(
	accountTransferDetails *AccountTransferDetails,
	name string,
	priority *int,
	instructionType *int,
	status *int,
	amount *float64,
	validFrom *time.Time,
	validTill *time.Time,
	recurrenceType *int,
	recurrenceFrequency *int,
	recurrenceInterval *int,
	recurrenceOnMonthDay *MonthDay,
	allowPartialTransfer bool,
) *AccountTransferStandingInstruction {
	var recurrenceOnDay *int
	var recurrenceOnMonth *int
	if recurrenceOnMonthDay != nil {
		d := recurrenceOnMonthDay.Day
		m := recurrenceOnMonthDay.Month
		recurrenceOnDay = &d
		recurrenceOnMonth = &m
	}

	var detailsID *int64
	if accountTransferDetails != nil {
		detailsID = &accountTransferDetails.ID
	}

	return &AccountTransferStandingInstruction{
		AccountTransferDetailsID: detailsID,
		AccountTransferDetails:   accountTransferDetails,
		Name:                     name,
		Priority:                 priority,
		InstructionType:          instructionType,
		Status:                   status,
		Amount:                   amount,
		ValidFrom:                validFrom,
		ValidTill:                validTill,
		RecurrenceType:           recurrenceType,
		RecurrenceFrequency:      recurrenceFrequency,
		RecurrenceInterval:       recurrenceInterval,
		RecurrenceOnDay:          recurrenceOnDay,
		RecurrenceOnMonth:        recurrenceOnMonth,
		AllowPartialTransfer:     allowPartialTransfer,
	}
}

func (s *AccountTransferStandingInstruction) UpdateLastRunDate(lastRunDate *time.Time) {
	s.LastRunDate = lastRunDate
}

func (s *AccountTransferStandingInstruction) UpdateStatus(status *int) {
	s.Status = status
}

// Delete soft-deletes the standing instruction by setting status to DELETED and appending "_deleted_<id>" to the name.
func (s *AccountTransferStandingInstruction) Delete() {
	deletedStatus := int(StandingInstructionStatusDeleted)
	s.Status = &deletedStatus
	s.Name = fmt.Sprintf("%s_deleted_%d", s.Name, s.ID)
}

// MonthDay is a local stand-in for java.time.MonthDay.
type MonthDay struct {
	Month int
	Day   int
}
