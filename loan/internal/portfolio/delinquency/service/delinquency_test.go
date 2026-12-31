package service_test

import (
	"testing"

	delsvc "github.com/jbkolaka/fineract-go/loan/internal/portfolio/delinquency/service"
)

func TestClassifyOverdueDays(t *testing.T) {
	m30 := int32(30)
	m60 := int32(60)
	ranges := []delsvc.DelinquencyRangeData{
		{ID: 1, Classification: "1-30", MinAgeDays: 1, MaxAgeDays: &m30},
		{ID: 2, Classification: "31-60", MinAgeDays: 31, MaxAgeDays: &m60},
		{ID: 3, Classification: "61+", MinAgeDays: 61, MaxAgeDays: nil},
	}
	if r := delsvc.ClassifyOverdueDays(0, ranges); r != nil {
		t.Fatalf("expected nil for 0 days, got %+v", r)
	}
	if r := delsvc.ClassifyOverdueDays(15, ranges); r == nil || r.Classification != "1-30" {
		t.Fatalf("expected 1-30, got %+v", r)
	}
	if r := delsvc.ClassifyOverdueDays(45, ranges); r == nil || r.Classification != "31-60" {
		t.Fatalf("expected 31-60, got %+v", r)
	}
	if r := delsvc.ClassifyOverdueDays(120, ranges); r == nil || r.Classification != "61+" {
		t.Fatalf("expected 61+, got %+v", r)
	}
}
