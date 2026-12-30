package domain

import (
	"time"
)

// StandingInstructionHistory maps to the m_account_transfer_standing_instructions_history table.
type StandingInstructionHistory struct {
	ID                    int64     `db:"id" json:"id"`
	StandingInstructionID int64     `db:"standing_instruction_id" json:"standingInstructionId"`
	Status                string    `db:"status" json:"status"`
	ExecutionTime         time.Time `db:"execution_time" json:"executionTime"`
	Amount                float64   `db:"amount" json:"amount"`
	ErrorLog              *string   `db:"error_log" json:"errorLog,omitempty"`
}

func newStandingInstructionHistory(
	standingInstructionID int64,
	status StandingInstructionHistoryStatus,
	amount float64,
	errorLog *string,
	tenantTime time.Time,
) *StandingInstructionHistory {
	return &StandingInstructionHistory{
		StandingInstructionID: standingInstructionID,
		Status:                string(status),
		ExecutionTime:         tenantTime,
		Amount:                amount,
		ErrorLog:              errorLog,
	}
}

// NewStandingInstructionTransferred creates a history record for a completed (success or partial) transfer.
func NewStandingInstructionTransferred(
	standingInstructionID int64,
	transferredAmount float64,
	status StandingInstructionHistoryStatus,
	tenantTime time.Time,
) *StandingInstructionHistory {
	return newStandingInstructionHistory(standingInstructionID, status, transferredAmount, nil, tenantTime)
}

// NewStandingInstructionFailed creates a history record for a failed run, recording 0 amount and truncating errorLog to 500 runes.
func NewStandingInstructionFailed(
	standingInstructionID int64,
	errorLog *string,
	tenantTime time.Time,
) *StandingInstructionHistory {
	return newStandingInstructionHistory(
		standingInstructionID,
		StandingInstructionHistoryStatusFailed,
		0,
		trimToColumn(errorLog, 500),
		tenantTime,
	)
}

func trimToColumn(val *string, maxLen int) *string {
	if val == nil {
		return nil
	}
	runes := []rune(*val)
	if len(runes) > maxLen {
		trimmed := string(runes[:maxLen])
		return &trimmed
	}
	return val
}
