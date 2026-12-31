package service_test

import (
	"testing"
	"time"

	wdservice "github.com/jbkolaka/fineract-go/client-organisation/internal/organisation/workingdays/service"
)

func TestIsWorkingDay(t *testing.T) {
	rule := "FREQ=WEEKLY;INTERVAL=1;BYDAY=MO,TU,WE,TH,FR"
	mon := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC) // Monday
	sat := time.Date(2026, 12, 26, 0, 0, 0, 0, time.UTC) // Saturday
	sun := time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC) // Sunday
	if !wdservice.IsWorkingDay(rule, mon) {
		t.Fatal("expected Monday to be a working day")
	}
	if wdservice.IsWorkingDay(rule, sat) || wdservice.IsWorkingDay(rule, sun) {
		t.Fatal("expected weekend to be non-working days")
	}
	if !wdservice.IsWorkingDay("", sat) {
		t.Fatal("empty rule should default to working day")
	}
}
