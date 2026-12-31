package reportingsvc

import (
	"strings"
	"testing"
)

func TestValidateSafeReportQuery(t *testing.T) {
	ok := []string{
		"SELECT id, display_name FROM m_client LIMIT 10",
		"WITH active AS (SELECT id FROM m_loan WHERE loan_status_id = 300) SELECT * FROM active;",
	}
	for _, q := range ok {
		if err := ValidateSafeReportQuery(q); err != nil {
			t.Fatalf("expected safe query %q to pass, got %v", q, err)
		}
	}
	bad := []string{
		"",
		"DELETE FROM m_client",
		"SELECT * FROM m_client; DROP TABLE m_client",
		"SELECT * FROM m_client -- comment",
		"SELECT * FROM m_client /* block */",
		"SELECT 1; SELECT 2",
	}
	for _, q := range bad {
		if err := ValidateSafeReportQuery(q); err == nil {
			t.Fatalf("expected unsafe query %q to fail", q)
		}
	}
}

func TestFormatCSV(t *testing.T) {
	out, err := FormatCSV([]string{"id", "name"}, [][]string{{"1", "Alice, Jr."}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(string(out), `"Alice, Jr."`) {
		t.Fatalf("expected quoted CSV field, got %q", string(out))
	}
}

func TestRenderTemplate(t *testing.T) {
	out, err := RenderTemplate("Hello {{.name}}, balance={{.balance}}", map[string]any{
		"name":    "Alice",
		"balance": "100.00",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out != "Hello Alice, balance=100.00" {
		t.Fatalf("unexpected rendered output: %q", out)
	}
	if _, err := RenderTemplate("Hello {{.missing}}", map[string]any{}); err == nil {
		t.Fatal("expected missing key error, got nil")
	}
}

func TestCalculateScorecardTotal(t *testing.T) {
	total, err := CalculateScorecardTotal([]string{"0.1", "0.2", "1.7"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := total.StringFixed(2); got != "2.00" {
		t.Fatalf("expected 2.00, got %s", got)
	}
}
