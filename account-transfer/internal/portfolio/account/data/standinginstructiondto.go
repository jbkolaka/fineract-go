package data

import (
	"time"
)

type StandingInstructionDTO struct {
	SearchParameters SearchParameters `json:"searchParameters"`
	TransferType     *int             `json:"transferType,omitempty"`
	ClientName       string           `json:"clientName,omitempty"`
	ClientID         *int64           `json:"clientId,omitempty"`
	FromAccountID    *int64           `json:"fromAccountId,omitempty"`
	FromAccountType  *int             `json:"fromAccountType,omitempty"`
	StartDateRange   *time.Time       `json:"startDateRange,omitempty"`
	EndDateRange     *time.Time       `json:"endDateRange,omitempty"`
}

func NewStandingInstructionDTO(
	searchParameters SearchParameters,
	transferType *int,
	clientName string,
	clientID *int64,
	fromAccountID *int64,
	fromAccountType *int,
	startDateRange *time.Time,
	endDateRange *time.Time,
) StandingInstructionDTO {
	return StandingInstructionDTO{
		SearchParameters: searchParameters,
		TransferType:     transferType,
		ClientName:       clientName,
		ClientID:         clientID,
		FromAccountID:    fromAccountID,
		FromAccountType:  fromAccountType,
		StartDateRange:   startDateRange,
		EndDateRange:     endDateRange,
	}
}
