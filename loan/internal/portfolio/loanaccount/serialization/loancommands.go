package serialization

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

// LoanApplicationCommand is the supported subset of the Fineract loan application payload.
type LoanApplicationCommand struct {
	ClientID   *int64  `json:"clientId"`
	GroupID    *int64  `json:"groupId"`
	ProductID  *int64  `json:"productId"`
	LoanType   *int    `json:"loanType"`
	AccountNo  *string `json:"accountNo"`
	ExternalID *string `json:"externalId"`

	Principal                 *float64 `json:"principal"`
	LoanTermFrequency         *int     `json:"loanTermFrequency"`
	LoanTermFrequencyType     *int     `json:"loanTermFrequencyType"`
	NumberOfRepayments        *int     `json:"numberOfRepayments"`
	RepaymentEvery            *int     `json:"repaymentEvery"`
	RepaymentFrequencyType    *int     `json:"repaymentFrequencyType"`
	FirstRepaymentDayOfMonth  *int     `json:"firstRepaymentDayOfMonth"`
	SecondRepaymentDayOfMonth *int     `json:"secondRepaymentDayOfMonth"`
	FixedLength               *int     `json:"fixedLength"`

	InterestRatePerPeriod                 *float64 `json:"interestRatePerPeriod"`
	InterestRateFrequencyType             *int     `json:"interestRateFrequencyType"`
	AmortizationType                      *int     `json:"amortizationType"`
	InterestType                          *int     `json:"interestType"`
	InterestCalculationPeriodType         *int     `json:"interestCalculationPeriodType"`
	AllowPartialPeriodInterestCalculation *bool    `json:"allowPartialPeriodInterestCalculation"`
	InArrearsTolerance                    *float64 `json:"inArrearsTolerance"`

	TransactionProcessingStrategyCode *string `json:"transactionProcessingStrategyCode"`

	GraceOnPrincipalPayment               *int `json:"graceOnPrincipalPayment"`
	RecurringMoratoriumOnPrincipalPeriods *int `json:"recurringMoratoriumOnPrincipalPeriods"`
	GraceOnInterestPayment                *int `json:"graceOnInterestPayment"`
	GraceOnInterestCharged                *int `json:"graceOnInterestCharged"`
	GraceOnArrearsAgeing                  *int `json:"graceOnArrearsAgeing"`

	ExpectedDisbursementDate *time.Time `json:"-"`
	SubmittedOnDate          *time.Time `json:"-"`

	LoanOfficerID *int64 `json:"loanOfficerId"`
	LoanPurposeID *int64 `json:"loanPurposeId"`
	FundID        *int64 `json:"fundId"`

	Locale     string `json:"locale"`
	DateFormat string `json:"dateFormat"`
}

type LoanApprovalCommand struct {
	ApprovedOnDate           *time.Time
	ApprovedLoanAmount       *float64
	ExpectedDisbursementDate *time.Time
	NetDisbursalAmount       *float64
	Note                     *string
}

type LoanRejectionCommand struct {
	RejectedOnDate *time.Time
	Note           *string
}

type LoanWithdrawalCommand struct {
	WithdrawnOnDate *time.Time
	Note            *string
}

type LoanDisbursementCommand struct {
	ActualDisbursementDate *time.Time
	TransactionAmount      *float64
	NetDisbursalAmount     *float64
	ExternalID             *string
	Note                   *string
}

type LoanRepaymentCommand struct {
	TransactionDate   *time.Time
	TransactionAmount *float64
	ExternalID        *string
	Note              *string
	PaymentTypeID     *int64
	AccountNumber     *string
	CheckNumber       *string
	ReceiptNumber     *string
	BankNumber        *string
	RoutingCode       *string
	Locale            string
	DateFormat        string
}

var applicationParameters = map[string]bool{
	"clientId": true, "groupId": true, "productId": true, "loanType": true, "accountNo": true, "externalId": true,
	"principal": true, "loanTermFrequency": true, "loanTermFrequencyType": true,
	"numberOfRepayments": true, "repaymentEvery": true, "repaymentFrequencyType": true,
	"firstRepaymentDayOfMonth": true, "secondRepaymentDayOfMonth": true, "fixedLength": true,
	"interestRatePerPeriod": true, "interestRateFrequencyType": true, "amortizationType": true,
	"interestType": true, "interestCalculationPeriodType": true, "allowPartialPeriodInterestCalculation": true,
	"inArrearsTolerance": true, "transactionProcessingStrategyCode": true,
	"graceOnPrincipalPayment": true, "recurringMoratoriumOnPrincipalPeriods": true,
	"graceOnInterestPayment": true, "graceOnInterestCharged": true, "graceOnArrearsAgeing": true,
	"expectedDisbursementDate": true, "submittedOnDate": true,
	"loanOfficerId": true, "loanPurposeId": true, "fundId": true,
	"locale": true, "dateFormat": true,
}

func ParseLoanApplicationCommand(cmd *core.JsonCommand) (LoanApplicationCommand, error) {
	if err := cmd.CheckForUnsupportedParameters(applicationParameters); err != nil {
		return LoanApplicationCommand{}, err
	}
	var c LoanApplicationCommand
	if err := json.Unmarshal([]byte(cmd.JSON), &c); err != nil {
		return c, &core.InvalidJsonException{}
	}
	c.Locale = strings.TrimSpace(c.Locale)
	c.DateFormat = strings.TrimSpace(c.DateFormat)
	var err error
	if c.ExpectedDisbursementDate, err = cmd.LocalDate("expectedDisbursementDate"); err != nil {
		return c, err
	}
	if c.SubmittedOnDate, err = cmd.LocalDate("submittedOnDate"); err != nil {
		return c, err
	}
	return c, nil
}

func ParseLoanApprovalCommand(cmd *core.JsonCommand) (LoanApprovalCommand, error) {
	supported := map[string]bool{
		"approvedOnDate": true, "approvedLoanAmount": true, "expectedDisbursementDate": true,
		"netDisbursalAmount": true, "note": true, "locale": true, "dateFormat": true, "loanId": true,
	}
	if err := cmd.CheckForUnsupportedParameters(supported); err != nil {
		return LoanApprovalCommand{}, err
	}
	var raw struct {
		ApprovedLoanAmount *float64 `json:"approvedLoanAmount"`
		NetDisbursalAmount *float64 `json:"netDisbursalAmount"`
		Note               *string  `json:"note"`
	}
	if err := json.Unmarshal([]byte(cmd.JSON), &raw); err != nil {
		return LoanApprovalCommand{}, &core.InvalidJsonException{}
	}
	var out LoanApprovalCommand
	out.ApprovedLoanAmount = raw.ApprovedLoanAmount
	out.NetDisbursalAmount = raw.NetDisbursalAmount
	out.Note = raw.Note
	var err error
	if out.ApprovedOnDate, err = cmd.LocalDate("approvedOnDate"); err != nil {
		return out, err
	}
	if out.ExpectedDisbursementDate, err = cmd.LocalDate("expectedDisbursementDate"); err != nil {
		return out, err
	}
	return out, nil
}

func ParseLoanRejectionCommand(cmd *core.JsonCommand) (LoanRejectionCommand, error) {
	supported := map[string]bool{"rejectedOnDate": true, "note": true, "locale": true, "dateFormat": true}
	if err := cmd.CheckForUnsupportedParameters(supported); err != nil {
		return LoanRejectionCommand{}, err
	}
	var raw struct {
		Note *string `json:"note"`
	}
	if err := json.Unmarshal([]byte(cmd.JSON), &raw); err != nil {
		return LoanRejectionCommand{}, &core.InvalidJsonException{}
	}
	out := LoanRejectionCommand{Note: raw.Note}
	var err error
	if out.RejectedOnDate, err = cmd.LocalDate("rejectedOnDate"); err != nil {
		return out, err
	}
	return out, nil
}

func ParseLoanWithdrawalCommand(cmd *core.JsonCommand) (LoanWithdrawalCommand, error) {
	supported := map[string]bool{"withdrawnOnDate": true, "eventDate": true, "note": true, "locale": true, "dateFormat": true}
	if err := cmd.CheckForUnsupportedParameters(supported); err != nil {
		return LoanWithdrawalCommand{}, err
	}
	var raw struct {
		Note *string `json:"note"`
	}
	if err := json.Unmarshal([]byte(cmd.JSON), &raw); err != nil {
		return LoanWithdrawalCommand{}, &core.InvalidJsonException{}
	}
	out := LoanWithdrawalCommand{Note: raw.Note}
	var err error
	if out.WithdrawnOnDate, err = cmd.LocalDate("withdrawnOnDate"); err != nil {
		return out, err
	}
	if out.WithdrawnOnDate == nil {
		out.WithdrawnOnDate, err = cmd.LocalDate("eventDate")
		if err != nil {
			return out, err
		}
	}
	return out, nil
}

func ParseLoanDisbursementCommand(cmd *core.JsonCommand) (LoanDisbursementCommand, error) {
	supported := map[string]bool{
		"actualDisbursementDate": true, "transactionAmount": true, "netDisbursalAmount": true,
		"externalId": true, "note": true, "locale": true, "dateFormat": true,
	}
	if err := cmd.CheckForUnsupportedParameters(supported); err != nil {
		return LoanDisbursementCommand{}, err
	}
	var raw struct {
		TransactionAmount  *float64 `json:"transactionAmount"`
		NetDisbursalAmount *float64 `json:"netDisbursalAmount"`
		ExternalID         *string  `json:"externalId"`
		Note               *string  `json:"note"`
	}
	if err := json.Unmarshal([]byte(cmd.JSON), &raw); err != nil {
		return LoanDisbursementCommand{}, &core.InvalidJsonException{}
	}
	out := LoanDisbursementCommand{
		TransactionAmount: raw.TransactionAmount, NetDisbursalAmount: raw.NetDisbursalAmount,
		ExternalID: raw.ExternalID, Note: raw.Note,
	}
	var err error
	if out.ActualDisbursementDate, err = cmd.LocalDate("actualDisbursementDate"); err != nil {
		return out, err
	}
	return out, nil
}

func ParseLoanRepaymentCommand(cmd *core.JsonCommand) (LoanRepaymentCommand, error) {
	supported := map[string]bool{
		"transactionDate": true, "transactionAmount": true, "externalId": true, "note": true,
		"paymentTypeId": true, "accountNumber": true, "checkNumber": true, "receiptNumber": true,
		"bankNumber": true, "routingCode": true, "locale": true, "dateFormat": true,
	}
	if err := cmd.CheckForUnsupportedParameters(supported); err != nil {
		return LoanRepaymentCommand{}, err
	}
	var raw struct {
		TransactionAmount *float64 `json:"transactionAmount"`
		ExternalID        *string  `json:"externalId"`
		Note              *string  `json:"note"`
		PaymentTypeID     *int64   `json:"paymentTypeId"`
		AccountNumber     *string  `json:"accountNumber"`
		CheckNumber       *string  `json:"checkNumber"`
		ReceiptNumber     *string  `json:"receiptNumber"`
		BankNumber        *string  `json:"bankNumber"`
		RoutingCode       *string  `json:"routingCode"`
		Locale            string   `json:"locale"`
		DateFormat        string   `json:"dateFormat"`
	}
	if err := json.Unmarshal([]byte(cmd.JSON), &raw); err != nil {
		return LoanRepaymentCommand{}, &core.InvalidJsonException{}
	}
	out := LoanRepaymentCommand{
		TransactionAmount: raw.TransactionAmount, ExternalID: raw.ExternalID, Note: raw.Note,
		PaymentTypeID: raw.PaymentTypeID, AccountNumber: raw.AccountNumber, CheckNumber: raw.CheckNumber,
		ReceiptNumber: raw.ReceiptNumber, BankNumber: raw.BankNumber, RoutingCode: raw.RoutingCode,
		Locale: strings.TrimSpace(raw.Locale), DateFormat: strings.TrimSpace(raw.DateFormat),
	}
	var err error
	if out.TransactionDate, err = cmd.LocalDate("transactionDate"); err != nil {
		return out, err
	}
	return out, nil
}
