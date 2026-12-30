package data

import (
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/core"

	account "github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/domain"
)

// MonthDay represents a month and day without a year (mirroring java.time.MonthDay).
type MonthDay struct {
	Month int `json:"month"`
	Day   int `json:"day"`
}

// StandingInstructionData represents a standing instruction data transfer object.
type StandingInstructionData struct {
	ID                   *int64                     `json:"id,omitempty"`
	AccountDetailID      *int64                     `json:"accountDetailId,omitempty"`
	Name                 string                     `json:"name,omitempty"`
	FromOffice           *OfficeData                `json:"fromOffice,omitempty"`
	FromClient           *ClientData                `json:"fromClient,omitempty"`
	FromAccountType      *core.EnumOptionData       `json:"fromAccountType,omitempty"`
	FromAccount          *PortfolioAccountData      `json:"fromAccount,omitempty"`
	ToOffice             *OfficeData                `json:"toOffice,omitempty"`
	ToClient             *ClientData                `json:"toClient,omitempty"`
	ToAccountType        *core.EnumOptionData       `json:"toAccountType,omitempty"`
	ToAccount            *PortfolioAccountData      `json:"toAccount,omitempty"`
	TransferType         *core.EnumOptionData       `json:"transferType,omitempty"`
	Priority             *core.EnumOptionData       `json:"priority,omitempty"`
	InstructionType      *core.EnumOptionData       `json:"instructionType,omitempty"`
	Status               *core.EnumOptionData       `json:"status,omitempty"`
	Amount               *float64                   `json:"amount,omitempty"`
	ValidFrom            *time.Time                 `json:"validFrom,omitempty"`
	ValidTill            *time.Time                 `json:"validTill,omitempty"`
	RecurrenceType       *core.EnumOptionData       `json:"recurrenceType,omitempty"`
	RecurrenceFrequency  *core.EnumOptionData       `json:"recurrenceFrequency,omitempty"`
	RecurrenceInterval   *int                       `json:"recurrenceInterval,omitempty"`
	RecurrenceOnMonthDay *MonthDay                  `json:"recurrenceOnMonthDay,omitempty"`
	AllowPartialTransfer bool                       `json:"allowPartialTransfer"`
	LastRunDate          *time.Time                 `json:"lastRunDate,omitempty"`
	Transactions         *Page[AccountTransferData] `json:"transactions,omitempty"`

	FromOfficeOptions          []OfficeData           `json:"fromOfficeOptions,omitempty"`
	FromClientOptions          []ClientData           `json:"fromClientOptions,omitempty"`
	FromAccountTypeOptions     []core.EnumOptionData  `json:"fromAccountTypeOptions,omitempty"`
	FromAccountOptions         []PortfolioAccountData `json:"fromAccountOptions,omitempty"`
	ToOfficeOptions            []OfficeData           `json:"toOfficeOptions,omitempty"`
	ToClientOptions            []ClientData           `json:"toClientOptions,omitempty"`
	ToAccountTypeOptions       []core.EnumOptionData  `json:"toAccountTypeOptions,omitempty"`
	ToAccountOptions           []PortfolioAccountData `json:"toAccountOptions,omitempty"`
	TransferTypeOptions        []core.EnumOptionData  `json:"transferTypeOptions,omitempty"`
	StatusOptions              []core.EnumOptionData  `json:"statusOptions,omitempty"`
	InstructionTypeOptions     []core.EnumOptionData  `json:"instructionTypeOptions,omitempty"`
	PriorityOptions            []core.EnumOptionData  `json:"priorityOptions,omitempty"`
	RecurrenceTypeOptions      []core.EnumOptionData  `json:"recurrenceTypeOptions,omitempty"`
	RecurrenceFrequencyOptions []core.EnumOptionData  `json:"recurrenceFrequencyOptions,omitempty"`
}

// StandingInstructionOption configures optional fields when constructing a StandingInstructionData.
type StandingInstructionOption func(*StandingInstructionData)

func WithFromAccountDetails(office *OfficeData, client *ClientData, accountType *core.EnumOptionData, account *PortfolioAccountData) StandingInstructionOption {
	return func(d *StandingInstructionData) {
		d.FromOffice = office
		d.FromClient = client
		d.FromAccountType = accountType
		d.FromAccount = account
	}
}

func WithToAccountDetails(office *OfficeData, client *ClientData, accountType *core.EnumOptionData, account *PortfolioAccountData) StandingInstructionOption {
	return func(d *StandingInstructionData) {
		d.ToOffice = office
		d.ToClient = client
		d.ToAccountType = accountType
		d.ToAccount = account
	}
}

func WithLastRunDate(lastRunDate *time.Time) StandingInstructionOption {
	return func(d *StandingInstructionData) {
		d.LastRunDate = lastRunDate
	}
}

// NewStandingInstructionTemplate creates a template StandingInstructionData populated with dropdown options.
func NewStandingInstructionTemplate(opts ...StandingInstructionOption) StandingInstructionData {
	d := StandingInstructionData{}
	for _, opt := range opts {
		opt(&d)
	}
	return d
}

// WithTemplateData returns a copy of StandingInstructionData enriched with template option lists.
func (d StandingInstructionData) WithTemplateData(template StandingInstructionData) StandingInstructionData {
	d.FromOfficeOptions = template.FromOfficeOptions
	d.FromClientOptions = template.FromClientOptions
	d.FromAccountTypeOptions = template.FromAccountTypeOptions
	d.FromAccountOptions = template.FromAccountOptions
	d.ToOfficeOptions = template.ToOfficeOptions
	d.ToClientOptions = template.ToClientOptions
	d.ToAccountTypeOptions = template.ToAccountTypeOptions
	d.ToAccountOptions = template.ToAccountOptions
	d.TransferTypeOptions = template.TransferTypeOptions
	d.StatusOptions = template.StatusOptions
	d.InstructionTypeOptions = template.InstructionTypeOptions
	d.PriorityOptions = template.PriorityOptions
	d.RecurrenceTypeOptions = template.RecurrenceTypeOptions
	d.RecurrenceFrequencyOptions = template.RecurrenceFrequencyOptions
	return d
}

// WithTransferData returns a copy of StandingInstructionData with paginated transfer history attached.
func (d StandingInstructionData) WithTransferData(transactions Page[AccountTransferData]) StandingInstructionData {
	d.Transactions = &transactions
	return d
}

// --- Domain Enum & Recurrence Helpers ---

func (d StandingInstructionData) InstructionTypeEnum() *domain.StandingInstructionType {
	if d.InstructionType == nil {
		return nil
	}
	v := domain.StandingInstructionTypeFromInt(int(d.InstructionType.ID))
	return &v
}

func (d StandingInstructionData) RecurrenceTypeEnum() *domain.AccountTransferRecurrenceType {
	if d.RecurrenceType == nil {
		return nil
	}
	v := domain.AccountTransferRecurrenceTypeFromInt(int(d.RecurrenceType.ID))
	return &v
}

func (d StandingInstructionData) RecurrenceFrequencyEnum() *PeriodFrequencyType {
	if d.RecurrenceFrequency == nil {
		return nil
	}
	v := PeriodFrequencyTypeFromInt(int(d.RecurrenceFrequency.ID))
	return &v
}

func (d StandingInstructionData) FromAccountTypeEnum() *account.PortfolioAccountType {
	if d.FromAccountType == nil {
		return nil
	}
	v := account.PortfolioAccountTypeFromInt(int(d.FromAccountType.ID))
	return &v
}

func (d StandingInstructionData) ToAccountTypeEnum() *account.PortfolioAccountType {
	if d.ToAccountType == nil {
		return nil
	}
	v := account.PortfolioAccountTypeFromInt(int(d.ToAccountType.ID))
	return &v
}

func (d StandingInstructionData) TransferTypeEnum() *domain.AccountTransferType {
	if d.TransferType == nil {
		return nil
	}
	v := domain.AccountTransferTypeFromInt(int(d.TransferType.ID))
	return &v
}

func (d StandingInstructionData) RecurrenceOnDay() int {
	if d.RecurrenceOnMonthDay == nil {
		return 0
	}
	return d.RecurrenceOnMonthDay.Day
}

func (d StandingInstructionData) RecurrenceOnMonth() int {
	if d.RecurrenceOnMonthDay == nil {
		return 0
	}
	return d.RecurrenceOnMonthDay.Month
}

func (d StandingInstructionData) ToTransferType() *int {
	transferType := d.TransferTypeEnum()
	if transferType == nil {
		return nil
	}
	if transferType.IsChargePayment() {
		v := int(LoanTransactionTypeChargePayment)
		return &v
	}
	if transferType.IsLoanRepayment() {
		v := int(LoanTransactionTypeRepayment)
		return &v
	}
	return nil
}

// PeriodFrequencyType is a local stand-in for the loan module's period frequency enum.
type PeriodFrequencyType int

func PeriodFrequencyTypeFromInt(v int) PeriodFrequencyType { return PeriodFrequencyType(v) }

func (p PeriodFrequencyType) Value() int { return int(p) }

const (
	LoanTransactionTypeChargePayment = 3
	LoanTransactionTypeRepayment     = 2
)
