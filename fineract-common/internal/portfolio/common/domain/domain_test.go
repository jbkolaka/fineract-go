package domain

import (
	"testing"
	"time"
)

func TestFrequencyAndNumericEnums(t *testing.T) {
	tests := []struct {
		name string
		got  int
		want int
	}{
		{"frequency semi-monthly", int(PeriodFrequencyTypeFromInt(6)), int(PeriodFrequencySemiMonthly)},
		{"frequency invalid ordinal", int(PeriodFrequencyTypeFromInt(5)), int(PeriodFrequencyInvalid)},
		{"month actual", int(DaysInMonthTypeFromInt(1)), int(DaysInMonthActual)},
		{"year 364", int(DaysInYearTypeFromInt(364)), int(DaysInYear364)},
		{"weekday sunday", int(DayOfWeekTypeFromInt(7)), int(Sunday)},
		{"nth day last", int(NthDayTypeFromInt(-1)), int(NthDayLast)},
		{"condition unknown", int(ConditionTypeFromInt(99)), int(ConditionInvalid)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Fatalf("got %d, want %d", tt.got, tt.want)
			}
		})
	}
}

func TestDayCounts(t *testing.T) {
	leapFebruary := time.Date(2024, time.February, 1, 0, 0, 0, 0, time.UTC)
	days, ok := DaysInMonthActual.NumberOfDays(&leapFebruary)
	if !ok || days != 29 {
		t.Fatalf("leap February: got (%d, %t), want (29, true)", days, ok)
	}
	yearEnd := time.Date(2024, time.January, 1, 0, 0, 0, 0, time.UTC)
	days, ok = DaysInYearActual.NumberOfDays(&yearEnd)
	if !ok || days != 366 {
		t.Fatalf("leap year: got (%d, %t), want (366, true)", days, ok)
	}
	if _, ok := DaysInMonthActual.NumberOfDays(nil); ok {
		t.Fatal("nil reference date should not produce a day count")
	}
}

func TestMonthlyDueDateResolver(t *testing.T) {
	roll := FirstDayOfNextMonth
	clamp := LastDayOfMonth
	tests := []struct {
		name      string
		date      time.Time
		seed      time.Time
		frequency PeriodFrequencyType
		strategy  *MonthEndDueDateStrategy
		want      string
	}{
		{"clamp short month", date("2025-02-28"), date("2025-01-31"), PeriodFrequencyMonths, &clamp, "2025-02-28"},
		{"roll short month", date("2025-02-28"), date("2025-01-31"), PeriodFrequencyMonths, &roll, "2025-03-01"},
		{"nil strategy defaults to clamp", date("2025-02-28"), date("2025-01-31"), PeriodFrequencyMonths, nil, "2025-02-28"},
		{"clamp leap February", date("2024-02-29"), date("2024-01-30"), PeriodFrequencyMonths, &clamp, "2024-02-29"},
		{"roll leap February", date("2024-02-29"), date("2024-01-30"), PeriodFrequencyMonths, &roll, "2024-03-01"},
		{"clamp 30-day month", date("2025-04-30"), date("2025-03-31"), PeriodFrequencyMonths, &clamp, "2025-04-30"},
		{"roll 30-day month", date("2025-04-30"), date("2025-03-31"), PeriodFrequencyMonths, &roll, "2025-05-01"},
		{"preserve anchor when possible", date("2025-03-28"), date("2025-01-31"), PeriodFrequencyMonths, &roll, "2025-03-31"},
		{"do not shift weekly dates", date("2025-02-28"), date("2025-01-31"), PeriodFrequencyWeeks, &roll, "2025-02-28"},
		{"do not shift non-month-end", date("2025-02-15"), date("2025-01-31"), PeriodFrequencyMonths, &roll, "2025-02-15"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := AdjustDate(tt.date, tt.seed, tt.frequency, tt.strategy)
			if formatted := got.Format("2006-01-02"); formatted != tt.want {
				t.Fatalf("got %s, want %s", formatted, tt.want)
			}
		})
	}
	timedDate := time.Date(2025, time.February, 28, 10, 15, 0, 0, time.UTC)
	timedSeed := time.Date(2025, time.January, 31, 10, 15, 0, 0, time.UTC)
	timedWant := time.Date(2025, time.March, 1, 10, 15, 0, 0, time.UTC)
	if got := AdjustDate(timedDate, timedSeed, PeriodFrequencyMonths, &roll); !got.Equal(timedWant) {
		t.Fatalf("AdjustDate changed wall-clock time: got %s, want %s", got, timedWant)
	}

	got := PlusMonths(date("2025-01-31"), 1, &roll)
	if got.Format("2006-01-02") != "2025-03-01" {
		t.Fatalf("PlusMonths got %s, want 2025-03-01", got.Format("2006-01-02"))
	}
	got, err := PlusPeriods(date("2024-02-29"), 1, DateUnitYear, &roll)
	if err != nil || got.Format("2006-01-02") != "2025-02-28" {
		t.Fatalf("PlusPeriods year got %s, %v; want 2025-02-28", got.Format("2006-01-02"), err)
	}
	if _, err := PlusPeriods(date("2025-01-01"), 1, 0, nil); err == nil {
		t.Fatal("unsupported date unit should return an error")
	}
	unrolled := Unroll(date("2025-03-01"), date("2025-01-31"), PeriodFrequencyMonths, &roll)
	if unrolled.Format("2006-01-02") != "2025-02-28" {
		t.Fatalf("Unroll got %s, want 2025-02-28", unrolled.Format("2006-01-02"))
	}
	if !KeepsAnchorDayAfter(date("2025-05-28")) || KeepsAnchorDayAfter(date("2025-05-27")) {
		t.Fatal("KeepsAnchorDayAfter must only be true from the 28th onward")
	}
}

func date(value string) time.Time {
	parsed, err := time.ParseInLocation("2006-01-02", value, time.UTC)
	if err != nil {
		panic(err)
	}
	return parsed
}
