package core_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

func TestDecimalAndMoney(t *testing.T) {
	a := core.MustParseDecimal("10.005")
	b := core.MustParseDecimal("0.005")
	if got := a.Add(b).StringFixed(2); got != "10.01" {
		t.Fatalf("add: want 10.01, got %s", got)
	}
	// Exact HALF_EVEN banker's rounding
	if got := core.MustParseDecimal("2.5").Round(0, core.RoundingHalfEven).StringFixed(0); got != "2" {
		t.Fatalf("half_even 2.5: want 2, got %s", got)
	}
	if got := core.MustParseDecimal("3.5").Round(0, core.RoundingHalfEven).StringFixed(0); got != "4" {
		t.Fatalf("half_even 3.5: want 4, got %s", got)
	}
	// HALF_UP
	if got := core.MustParseDecimal("2.5").Round(0, core.RoundingHalfUp).StringFixed(0); got != "3" {
		t.Fatalf("half_up 2.5: want 3, got %s", got)
	}
	// Division by zero
	if _, err := a.Div(core.ZeroDecimal()); err == nil {
		t.Fatal("expected division by zero error")
	}
	// Exact 0.1 + 0.2 == 0.3
	sum := core.MustParseDecimal("0.1").Add(core.MustParseDecimal("0.2"))
	if !sum.Equal(core.MustParseDecimal("0.3")) {
		t.Fatalf("0.1 + 0.2 != 0.3: %s", sum.StringFixed(10))
	}

	usd := core.MonetaryCurrency{Code: "USD", DigitsAfterDec: 2}
	eur := core.MonetaryCurrency{Code: "EUR", DigitsAfterDec: 2}
	m1 := core.NewMoney(usd, core.MustParseDecimal("100.12"))
	m2 := core.NewMoney(usd, core.MustParseDecimal("0.88"))
	total, err := m1.Plus(m2)
	if err != nil {
		t.Fatal(err)
	}
	if total.String() != "USD 101.00" {
		t.Fatalf("want USD 101.00, got %s", total.String())
	}
	if _, err := m1.Plus(core.ZeroMoney(eur)); err == nil {
		t.Fatal("expected currency mismatch error")
	}
}

func TestPaginationNormalize(t *testing.T) {
	p := core.PaginationParameters{Offset: -5, Limit: 99999, OrderBy: "name", SortOrder: "desc"}
	allow := map[string]string{"name": "display_name", "id": "id"}
	if err := p.Normalize(allow, "id"); err != nil {
		t.Fatal(err)
	}
	if p.Offset != 0 || p.Limit != core.MaxPageLimit || p.OrderBy != "display_name" || p.SortOrder != "DESC" {
		t.Fatalf("unexpected normalized pagination: %+v", p)
	}
	bad := core.PaginationParameters{OrderBy: "name; DROP TABLE m_client"}
	if err := bad.Normalize(allow, "id"); err == nil {
		t.Fatal("expected SQL injection orderBy to be rejected")
	}
}

func TestDateUtil(t *testing.T) {
	d, err := core.ParseLocalDate("28 December 2026", "dd MMMM yyyy")
	if err != nil {
		t.Fatal(err)
	}
	if got := core.FormatLocalDate(d); got != "2026-12-28" {
		t.Fatalf("want 2026-12-28, got %s", got)
	}
	arr := core.DateToArray(d)
	if arr != [3]int{2026, 12, 28} {
		t.Fatalf("unexpected date array: %v", arr)
	}
	d2, err := core.ArrayToDate(arr[:])
	if err != nil || !d2.Equal(d) {
		t.Fatalf("round-trip failed: %v %v", d2, err)
	}
	if _, err := core.ArrayToDate([]int{2026, 2, 30}); err == nil {
		t.Fatal("expected invalid calendar date error")
	}
	if !core.IsValidDateFormat("yyyy-MM-dd") || core.IsValidDateFormat("nope") {
		t.Fatal("unexpected IsValidDateFormat result")
	}
	if !core.IsValidLocale("en_US") || core.IsValidLocale("INVALID_123_4_5") {
		t.Fatal("unexpected IsValidLocale result")
	}
}

func TestPlatformHelpersAndWrappedErrors(t *testing.T) {
	base := &core.ConflictException{DefaultUserMessage: "duplicate entry"}
	wrapped := fmt.Errorf("create office: %w", base)
	he, ok := core.ToHTTPError(wrapped)
	if !ok || he.Status() != 409 {
		t.Fatalf("expected wrapped 409 HTTPError, got ok=%v he=%v", ok, he)
	}

	bd := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	ctx := core.WithBusinessDates(context.Background(), map[core.BusinessDateType]time.Time{
		core.BusinessDateTypeBusiness: bd,
	})
	if !core.BusinessDateFromContext(ctx, core.BusinessDateTypeBusiness).Equal(bd) {
		t.Fatal("business date mismatch")
	}
	ctx = core.WithTenantID(ctx, "acme")
	ctx = core.WithRequestID(ctx, "req-1")
	ctx = core.WithIdempotencyKey(ctx, "idem-1")
	if core.TenantIDFromContext(ctx) != "acme" || core.RequestIDFromContext(ctx) != "req-1" || core.IdempotencyKeyFromContext(ctx) != "idem-1" {
		t.Fatal("context metadata mismatch")
	}
	if got := core.FormatAccountNumber(42, "CL"); got != "CL000000042" {
		t.Fatalf("want CL000000042, got %s", got)
	}
	if err := (core.InstanceMode{WriteEnabled: false}).RequireWrite(); err == nil {
		t.Fatal("expected write-disabled error")
	}

	cache := core.NewTTLCache[string, int](50 * time.Millisecond)
	cache.Set("k", 7)
	if v, ok := cache.Get("k"); !ok || v != 7 {
		t.Fatalf("cache miss: %v %v", v, ok)
	}
	time.Sleep(60 * time.Millisecond)
	if _, ok := cache.Get("k"); ok {
		t.Fatal("expected cache entry to expire")
	}
}
