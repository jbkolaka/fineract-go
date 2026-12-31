package domain

import (
	"math"
	"time"
)

// GenerateSchedule translates the default Fineract repayment schedule for the
// supported product terms: equal principal or equal installments, flat or declining
// balance interest, and same-as-repayment or daily interest calculation.
func GenerateSchedule(loan *Loan, disbursementDate time.Time) []RepaymentScheduleInstallment {
	n := loan.NumberOfRepayments
	if n <= 0 {
		return nil
	}
	start := dateOnly(disbursementDate)
	fromDates := make([]time.Time, n)
	dueDates := make([]time.Time, n)
	days := make([]int, n)
	prev := start
	for i := 0; i < n; i++ {
		fromDates[i] = prev
		dueDates[i] = nextDueDate(prev, loan.RepaymentEvery, loan.RepaymentFrequencyType, loan.FirstRepaymentDayOfMonth, loan.SecondRepaymentDayOfMonth)
		days[i] = int(dueDates[i].Sub(fromDates[i]).Hours() / 24)
		prev = dueDates[i]
	}

	annualRate := loan.AnnualInterestRate
	if annualRate == 0 {
		annualRate = annualRateFromPeriod(loan.InterestRatePerPeriod, loan.InterestRateFrequencyType)
	}
	periodRate := periodRateFor(loan.RepaymentEvery, loan.RepaymentFrequencyType, annualRate)
	if loan.InterestRateFrequencyType == loan.RepaymentFrequencyType && loan.RepaymentEvery == 1 {
		periodRate = loan.InterestRatePerPeriod
	}

	gracePrincipal := loan.GraceOnPrincipalPayment
	if gracePrincipal < 0 {
		gracePrincipal = 0
	}
	if gracePrincipal >= n {
		gracePrincipal = n - 1
	}
	interestGrace := loan.GraceOnInterestPayment
	if loan.GraceOnInterestCharged > interestGrace {
		interestGrace = loan.GraceOnInterestCharged
	}
	if interestGrace < 0 {
		interestGrace = 0
	}
	if interestGrace > n {
		interestGrace = n
	}

	installments := make([]RepaymentScheduleInstallment, n)
	remainingPrincipal := loan.Principal
	principalPerPeriod := 0.0
	if loan.AmortizationType == AmortizationEqualPrincipal {
		principalPerPeriod = round2(loan.Principal / float64(n-gracePrincipal))
	}

	// Fixed installment for declining balance equal installments.
	emi := 0.0
	if loan.AmortizationType == AmortizationEqualInstallments && loan.InterestType == InterestDecliningBalance {
		m := n - gracePrincipal
		if m > 0 {
			r := periodRate / 100
			if r == 0 {
				emi = round2(loan.Principal / float64(m))
			} else {
				emi = round2(loan.Principal * r / (1 - math.Pow(1+r, -float64(m))))
			}
		}
	}

	// Flat total interest is fixed over the loan life.
	flatTotalInterest := 0.0
	if loan.InterestType == InterestFlat {
		eligiblePeriods := n - interestGrace
		if eligiblePeriods < 0 {
			eligiblePeriods = 0
		}
		if loan.InterestCalculationPeriodType == InterestPeriodSameAsRepaymentPeriod {
			flatTotalInterest = round2(loan.Principal * periodRate / 100 * float64(eligiblePeriods))
		} else {
			totalDays := 0
			for i := gracePrincipal; i < n; i++ {
				totalDays += days[i]
			}
			flatTotalInterest = round2(loan.Principal * annualRate / 100 * float64(totalDays) / float64(annualRateYear(start, loan.DaysInYearType)))
		}
	}
	flatInterestPerPeriod := 0.0
	if n-interestGrace > 0 {
		flatInterestPerPeriod = round2(flatTotalInterest / float64(n-interestGrace))
	}

	for i := 0; i < n; i++ {
		inst := RepaymentScheduleInstallment{
			Installment:  i + 1,
			FromDate:     fromDates[i],
			DueDate:      dueDates[i],
			DaysInPeriod: days[i],
		}
		principalDue := 0.0
		interestDue := 0.0

		if loan.InterestType == InterestFlat {
			if i >= interestGrace {
				interestDue = flatInterestPerPeriod
				if i == n-1 {
					interestDue = round2(flatTotalInterest - flatInterestPerPeriod*float64(n-interestGrace-1))
				}
			}
		} else {
			// Declining balance interest on the outstanding principal.
			if i >= interestGrace {
				if loan.InterestCalculationPeriodType == InterestPeriodSameAsRepaymentPeriod {
					interestDue = round2(remainingPrincipal * periodRate / 100)
				} else {
					yearDays := float64(daysInYear(annualRateYear(fromDates[i], loan.DaysInYearType)))
					interestDue = round2(remainingPrincipal * annualRate / 100 * float64(days[i]) / yearDays)
				}
			}
		}

		if i < gracePrincipal {
			principalDue = 0
		} else if i == n-1 {
			principalDue = round2(remainingPrincipal)
		} else if loan.AmortizationType == AmortizationEqualPrincipal {
			principalDue = principalPerPeriod
			if principalDue > remainingPrincipal {
				principalDue = round2(remainingPrincipal)
			}
		} else {
			principalDue = round2(emi - interestDue)
			if principalDue < 0 {
				principalDue = 0
			}
			if principalDue > remainingPrincipal {
				principalDue = round2(remainingPrincipal)
			}
		}

		if loan.InterestType == InterestDecliningBalance && loan.AmortizationType == AmortizationEqualInstallments {
			// Keep total installment fixed for non-grace periods where possible.
			if i >= gracePrincipal && i < n-1 {
				principalDue = round2(emi - interestDue)
				if principalDue < 0 {
					principalDue = 0
				}
				if principalDue > remainingPrincipal {
					principalDue = round2(remainingPrincipal)
				}
			}
		}

		inst.PrincipalAmount = principalDue
		inst.InterestAmount = interestDue
		remainingPrincipal = round2(remainingPrincipal - principalDue)
		if remainingPrincipal < 0 {
			remainingPrincipal = 0
		}
		installments[i] = inst
	}
	return installments
}

func dateOnly(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func addMonthsClamped(d time.Time, months int) time.Time {
	targetFirst := time.Date(d.Year(), d.Month()+time.Month(months), 1, 0, 0, 0, 0, time.UTC)
	lastDay := time.Date(targetFirst.Year(), targetFirst.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
	day := d.Day()
	if day > lastDay {
		day = lastDay
	}
	return time.Date(targetFirst.Year(), targetFirst.Month(), day, 0, 0, 0, 0, time.UTC)
}

func nextDueDate(from time.Time, every, frequency int, firstDay, secondDay *int) time.Time {
	if every <= 0 {
		every = 1
	}
	switch frequency {
	case PeriodDays:
		return from.AddDate(0, 0, every)
	case PeriodWeeks:
		return from.AddDate(0, 0, 7*every)
	case PeriodMonths:
		return addMonthsClamped(from, every)
	case PeriodYears:
		return addMonthsClamped(from, 12*every)
	case PeriodSemiMonthly:
		d1, d2 := 1, 15
		if firstDay != nil {
			d1 = *firstDay
		}
		if secondDay != nil {
			d2 = *secondDay
		}
		year, month := from.Year(), from.Month()
		// Check this month's due days after from.
		for _, day := range []int{d1, d2} {
			candidate := dayInMonth(year, month, day)
			if candidate.After(from) {
				return candidate
			}
		}
		year, month = nextMonth(year, month)
		return dayInMonth(year, month, d1)
	default:
		return addMonthsClamped(from, every)
	}
}

func nextMonth(year int, month time.Month) (int, time.Month) {
	if month == time.December {
		return year + 1, time.January
	}
	return year, month + 1
}

func dayInMonth(year int, month time.Month, day int) time.Time {
	last := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
	if day > last {
		day = last
	}
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func annualRateFromPeriod(rate float64, frequency int) float64 {
	switch frequency {
	case PeriodMonths:
		return rate * 12
	case PeriodYears:
		return rate
	case PeriodDays:
		return rate * 365
	case PeriodWeeks:
		return rate * 52
	default:
		return rate
	}
}

func periodRateFor(every, frequency int, annualRate float64) float64 {
	if every <= 0 {
		every = 1
	}
	switch frequency {
	case PeriodDays:
		return annualRate * float64(every) / 365
	case PeriodWeeks:
		return annualRate * float64(every*7) / 365
	case PeriodMonths:
		return annualRate * float64(every) / 12
	case PeriodYears:
		return annualRate * float64(every)
	case PeriodSemiMonthly:
		return annualRate / 24
	default:
		return annualRate * float64(every) / 12
	}
}

func annualRateYear(t time.Time, daysInYearType int) int {
	switch daysInYearType {
	case 360, 364, 365:
		return daysInYearType
	default:
		if time.Date(t.Year(), time.December, 31, 0, 0, 0, 0, time.UTC).YearDay() == 366 {
			return 366
		}
		return 365
	}
}

func daysInYear(year int) int {
	if time.Date(year, time.December, 31, 0, 0, 0, 0, time.UTC).YearDay() == 366 {
		return 366
	}
	return 365
}
