package command

import (
	"encoding/json"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

var supportedParameters = map[string]bool{
	"officeId": true, "transactionDate": true, "comments": true, "credits": true, "debits": true,
	"locale": true, "dateFormat": true, "referenceNumber": true, "useAccountingRule": true,
	"accountingRule": true, "amount": true, "currencyCode": true, "paymentTypeId": true,
	"accountNumber": true, "checkNumber": true, "routingCode": true, "receiptNumber": true,
	"bankNumber": true, "externalAssetOwner": true,
}

type SingleDebitOrCreditEntryCommand struct {
	GlAccountID   *int64
	Amount        *big.Rat
	AmountInvalid bool
	Comments      string
}

type JournalEntryCommand struct {
	OfficeID           *int64
	CurrencyCode       string
	TransactionDate    *time.Time
	TransactionDateRaw string
	Comments           string
	ReferenceNumber    string
	AccountingRuleID   *int64
	Amount             *big.Rat
	AmountInvalid      bool
	PaymentTypeID      *int64
	AccountNumber      string
	CheckNumber        string
	ReceiptNumber      string
	BankNumber         string
	RoutingCode        string
	Credits            []SingleDebitOrCreditEntryCommand
	Debits             []SingleDebitOrCreditEntryCommand
	CreditsPresent     bool
	DebitsPresent      bool
	Locale             string
	DateFormat         string
	ExternalAssetOwner string
}

func FromJson(cmd *core.JsonCommand) (*JournalEntryCommand, error) {
	if err := cmd.CheckForUnsupportedParameters(supportedParameters); err != nil {
		return nil, err
	}
	out := &JournalEntryCommand{
		OfficeID:           cmd.ExtractLong("officeId"),
		CurrencyCode:       cmd.ExtractString("currencyCode"),
		TransactionDateRaw: cmd.ExtractString("transactionDate"),
		Comments:           cmd.ExtractString("comments"),
		ReferenceNumber:    cmd.ExtractString("referenceNumber"),
		AccountingRuleID:   cmd.ExtractLong("accountingRule"),
		PaymentTypeID:      cmd.ExtractLong("paymentTypeId"),
		AccountNumber:      cmd.ExtractString("accountNumber"),
		CheckNumber:        cmd.ExtractString("checkNumber"),
		ReceiptNumber:      cmd.ExtractString("receiptNumber"),
		BankNumber:         cmd.ExtractString("bankNumber"),
		RoutingCode:        cmd.ExtractString("routingCode"),
		Locale:             cmd.ExtractLocale(),
		DateFormat:         cmd.ExtractString("dateFormat"),
		ExternalAssetOwner: cmd.ExtractString("externalAssetOwner"),
	}
	date, err := cmd.LocalDate("transactionDate")
	if err != nil {
		return nil, err
	}
	out.TransactionDate = date
	if raw, ok := cmd.Value["amount"]; ok && raw != nil {
		rat, invalid := parseAmount(raw)
		out.Amount = rat
		out.AmountInvalid = invalid
	}
	if raw, ok := cmd.Value["credits"]; ok {
		if arr, ok := raw.([]any); ok {
			out.CreditsPresent = true
			out.Credits = parseLines(arr)
		}
	}
	if raw, ok := cmd.Value["debits"]; ok {
		if arr, ok := raw.([]any); ok {
			out.DebitsPresent = true
			out.Debits = parseLines(arr)
		}
	}
	return out, nil
}

func parseLines(arr []any) []SingleDebitOrCreditEntryCommand {
	out := make([]SingleDebitOrCreditEntryCommand, len(arr))
	for i, item := range arr {
		obj, _ := item.(map[string]any)
		var line SingleDebitOrCreditEntryCommand
		if obj != nil {
			if raw, ok := obj["glAccountId"]; ok && raw != nil {
				line.GlAccountID = toLong(raw)
			}
			if raw, ok := obj["amount"]; ok && raw != nil {
				rat, invalid := parseAmount(raw)
				line.Amount = rat
				line.AmountInvalid = invalid
			}
			if raw, ok := obj["comments"]; ok && raw != nil {
				if s, ok := raw.(string); ok {
					line.Comments = s
				}
			}
		}
		out[i] = line
	}
	return out
}

func toLong(raw any) *int64 {
	switch v := raw.(type) {
	case float64:
		n := int64(v)
		return &n
	case json.Number:
		n, err := v.Int64()
		if err == nil {
			return &n
		}
		return nil
	case string:
		n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		if err == nil {
			return &n
		}
		return nil
	case int64:
		n := v
		return &n
	case int:
		n := int64(v)
		return &n
	default:
		return nil
	}
}

// parseAmount returns nil with invalid=false for null/blank, and invalid=true when the value is not a number.
func parseAmount(raw any) (*big.Rat, bool) {
	var s string
	switch v := raw.(type) {
	case string:
		s = strings.TrimSpace(v)
		if s == "" {
			return nil, false
		}
	case float64:
		s = strconv.FormatFloat(v, 'f', -1, 64)
	case int:
		s = strconv.Itoa(v)
	case int64:
		s = strconv.FormatInt(v, 10)
	case json.Number:
		s = v.String()
	default:
		return nil, true
	}
	rat, ok := new(big.Rat).SetString(s)
	if !ok {
		return nil, true
	}
	return rat, false
}

func (c *JournalEntryCommand) ValidateForCreate() error {
	return c.validate(false)
}

func (c *JournalEntryCommand) ValidateForOpeningBalance() error {
	return c.validate(true)
}

func (c *JournalEntryCommand) validate(zeroLineAmountAllowed bool) error {
	v := core.NewDataValidatorBuilder(nil).Resource("GLJournalEntry")
	v.Reset().Parameter("transactionDate").Value(c.TransactionDateRaw).NotBlank()
	v.Reset().Parameter("officeId").Value(c.OfficeID).NotNull().IntegerGreaterThanZero()
	v.Reset().Parameter("currencyCode").Value(c.CurrencyCode).NotBlank()
	v.Reset().Parameter("comments").Value(c.Comments).IgnoreIfNull().NotExceedingLengthOf(500)
	v.Reset().Parameter("referenceNumber").Value(c.ReferenceNumber).IgnoreIfNull().NotExceedingLengthOf(100)
	v.Reset().Parameter("accountingRule").Value(c.AccountingRuleID).IgnoreIfNull().LongGreaterThanZero()
	v.Reset().Parameter("paymentTypeId").Value(c.PaymentTypeID).IgnoreIfNull().LongGreaterThanZero()
	v.Reset().Parameter("externalAssetOwner").Value(c.ExternalAssetOwner).IgnoreIfNull().NotExceedingLengthOf(100)
	if c.CreditsPresent {
		validateLines(v, "credits", c.Credits, zeroLineAmountAllowed)
	}
	if c.DebitsPresent {
		validateLines(v, "debits", c.Debits, zeroLineAmountAllowed)
	}
	if c.AmountInvalid {
		v.Reset().Parameter("amount").Value("").FailWithExactCodeAndMessage(
			"validation.msg.GLJournalEntry.amount.not.a.number",
			"The parameter `amount` must be a number.", "")
	} else if c.Amount != nil && c.Amount.Sign() < 0 {
		v.Reset().Parameter("amount").Value(""+c.Amount.FloatString(6)).FailWithExactCodeAndMessage(
			"validation.msg.GLJournalEntry.amount.not.zero.or.greater",
			"The parameter `amount` must be greater than or equal to 0.", c.Amount.FloatString(6), 0)
	}
	if v.HasError() {
		return &core.PlatformApiDataValidationException{Errors: v.DataValidationErrors}
	}
	return nil
}

func validateSingle(v *core.DataValidatorBuilder, paramSuffix string, index int, line SingleDebitOrCreditEntryCommand, zeroAmountAllowed bool) {
	glParam := fmt.Sprintf("%s[%d].glAccountId", paramSuffix, index)
	amountParam := fmt.Sprintf("%s[%d].amount", paramSuffix, index)
	v.Reset().Parameter(glParam).Value(line.GlAccountID).NotNull().IntegerGreaterThanZero()
	if line.AmountInvalid {
		v.Reset().Parameter(amountParam).Value("").FailWithExactCodeAndMessage(
			"validation.msg.GLJournalEntry."+amountParam+".not.a.number",
			"The parameter `"+amountParam+"` must be a number.", "")
		return
	}
	v.Reset().Parameter(amountParam).Value(ratValue(line.Amount)).NotNull()
	if line.Amount == nil {
		return
	}
	if zeroAmountAllowed {
		if line.Amount.Sign() < 0 {
			v.Reset().Parameter(amountParam).Value(ratValue(line.Amount)).FailWithExactCodeAndMessage(
				"validation.msg.GLJournalEntry."+amountParam+".not.zero.or.greater",
				"The parameter `"+amountParam+"` must be greater than or equal to 0.", ratValue(line.Amount), 0)
		}
	} else if line.Amount.Sign() <= 0 {
		v.Reset().Parameter(amountParam).Value(ratValue(line.Amount)).FailWithExactCodeAndMessage(
			"validation.msg.GLJournalEntry."+amountParam+".not.greater.than.zero",
			"The parameter `"+amountParam+"` must be greater than 0.", ratValue(line.Amount), 0)
	}
}

func validateLines(v *core.DataValidatorBuilder, paramSuffix string, lines []SingleDebitOrCreditEntryCommand, zeroAmountAllowed bool) {
	if len(lines) == 0 {
		validateSingle(v, paramSuffix, 0, SingleDebitOrCreditEntryCommand{}, zeroAmountAllowed)
		return
	}
	for i, line := range lines {
		validateSingle(v, paramSuffix, i, line, zeroAmountAllowed)
	}
}

func ratValue(rat *big.Rat) any {
	if rat == nil {
		return nil
	}
	f, _ := rat.Float64()
	return f
}
