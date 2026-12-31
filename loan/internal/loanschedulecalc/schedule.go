package loanschedulecalc

import (
	"errors"
	"math"
	"strconv"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

type InterestMethod int

const (
	InterestMethodDecliningBalance InterestMethod = 0
	InterestMethodFlat             InterestMethod = 1
)

type ScheduleRequest struct {
	Principal         core.Decimal
	AnnualRatePct     core.Decimal
	Installments      int
	DisbursementDate  time.Time
	PeriodDays        int // e.g., 30 for monthly approximation when calendar-month stepping is not selected
	UseMonthlyDates   bool
	InterestMethod    InterestMethod
	CurrencyScale     int
}

type Installment struct {
	Period            int          `json:"period"`
	DueDate           string       `json:"dueDate"`
	PrincipalDue      core.Decimal `json:"-"`
	InterestDue       core.Decimal `json:"-"`
	TotalDue          core.Decimal `json:"-"`
	PrincipalBalance  core.Decimal `json:"-"`
	PrincipalDueStr   string       `json:"principalDue"`
	InterestDueStr    string       `json:"interestDue"`
	TotalDueStr       string       `json:"totalDue"`
	BalanceStr        string       `json:"principalLoanBalanceOutstanding"`
}

// GenerateSchedule builds an exact-decimal repayment schedule guaranteeing sum(PrincipalDue) == Principal.
func GenerateSchedule(req ScheduleRequest) ([]Installment, error) {
	if !req.Principal.IsPositive() {
		return nil, errors.New("principal must be positive")
	}
	if req.AnnualRatePct.IsNegative() {
		return nil, errors.New("annual rate cannot be negative")
	}
	if req.Installments <= 0 {
		return nil, errors.New("installments must be positive")
	}
	scale := req.CurrencyScale
	if scale < 0 {
		scale = 2
	}
	n := core.DecimalFromInt64(int64(req.Installments))
	hundred := core.DecimalFromInt64(100)
	periodsPerYear := core.DecimalFromInt64(12)
	if !req.UseMonthlyDates && req.PeriodDays > 0 {
		periodsPerYear, _ = core.DecimalFromInt64(365).Div(core.DecimalFromInt64(int64(req.PeriodDays)))
	}
	periodicRate, err := req.AnnualRatePct.Div(hundred.Mul(periodsPerYear))
	if err != nil {
		return nil, err
	}

	remaining := req.Principal.Round(scale, core.RoundingHalfEven)
	out := make([]Installment, 0, req.Installments)

	switch req.InterestMethod {
	case InterestMethodFlat:
		evenPrincipal, _ := req.Principal.Div(n)
		evenPrincipal = evenPrincipal.Round(scale, core.RoundingHalfEven)
		evenInterest := req.Principal.Mul(periodicRate).Round(scale, core.RoundingHalfEven)
		for p := 1; p <= req.Installments; p++ {
			prin := evenPrincipal
			if p == req.Installments {
				prin = remaining
			}
			remaining = remaining.Sub(prin)
			total := prin.Add(evenInterest)
			out = append(out, Installment{
				Period:           p,
				DueDate:          dueDate(req.DisbursementDate, p, req.UseMonthlyDates, req.PeriodDays),
				PrincipalDue:     prin,
				InterestDue:      evenInterest,
				TotalDue:         total,
				PrincipalBalance: remaining,
				PrincipalDueStr:  prin.StringFixed(scale),
				InterestDueStr:   evenInterest.StringFixed(scale),
				TotalDueStr:      total.StringFixed(scale),
				BalanceStr:       remaining.StringFixed(scale),
			})
		}
	case InterestMethodDecliningBalance:
		// Compute target equal payment (EMI) when rate > 0.
		var emi core.Decimal
		if periodicRate.IsZero() {
			emi, _ = req.Principal.Div(n)
			emi = emi.Round(scale, core.RoundingHalfEven)
		} else {
			rFloat, _ := strconv.ParseFloat(periodicRate.StringFixed(12), 64)
			pow := math.Pow(1+rFloat, float64(req.Installments))
			factor := (rFloat * pow) / (pow - 1)
			factorDec, err := core.ParseDecimal(strconv.FormatFloat(factor, 'f', 12, 64))
			if err != nil {
				return nil, err
			}
			emi = req.Principal.Mul(factorDec).Round(scale, core.RoundingHalfEven)
		}
		for p := 1; p <= req.Installments; p++ {
			interest := remaining.Mul(periodicRate).Round(scale, core.RoundingHalfEven)
			prin := emi.Sub(interest)
			if p == req.Installments || prin.Cmp(remaining) > 0 {
				prin = remaining
			}
			if prin.IsNegative() {
				prin = core.ZeroDecimal()
			}
			remaining = remaining.Sub(prin)
			total := prin.Add(interest)
			out = append(out, Installment{
				Period:           p,
				DueDate:          dueDate(req.DisbursementDate, p, req.UseMonthlyDates, req.PeriodDays),
				PrincipalDue:     prin,
				InterestDue:      interest,
				TotalDue:         total,
				PrincipalBalance: remaining,
				PrincipalDueStr:  prin.StringFixed(scale),
				InterestDueStr:   interest.StringFixed(scale),
				TotalDueStr:      total.StringFixed(scale),
				BalanceStr:       remaining.StringFixed(scale),
			})
		}
	default:
		return nil, errors.New("unsupported interest method")
	}
	return out, nil
}

func dueDate(start time.Time, period int, monthly bool, periodDays int) string {
	d := start.UTC()
	if monthly || periodDays <= 0 {
		return d.AddDate(0, period, 0).Format("2006-01-02")
	}
	return d.AddDate(0, 0, period*periodDays).Format("2006-01-02")
}

// RepaymentAllocation holds the split of a repayment across standard Fineract buckets.
type RepaymentAllocation struct {
	PenaltyPaid   core.Decimal
	FeePaid       core.Decimal
	InterestPaid  core.Decimal
	PrincipalPaid core.Decimal
	Overpaid      core.Decimal
}

// AllocateRepayment applies payment using Fineract's standard order: Penalties -> Fees -> Interest -> Principal -> Overpayment.
func AllocateRepayment(payment, penaltyDue, feeDue, interestDue, principalDue core.Decimal) RepaymentAllocation {
	left := payment
	take := func(due core.Decimal) core.Decimal {
		if !left.IsPositive() || !due.IsPositive() {
			return core.ZeroDecimal()
		}
		if left.Cmp(due) >= 0 {
			left = left.Sub(due)
			return due
		}
		paid := left
		left = core.ZeroDecimal()
		return paid
	}
	return RepaymentAllocation{
		PenaltyPaid:   take(penaltyDue),
		FeePaid:       take(feeDue),
		InterestPaid:  take(interestDue),
		PrincipalPaid: take(principalDue),
		Overpaid:      left,
	}
}
