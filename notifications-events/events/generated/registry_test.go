package generated

import (
	"encoding/json"
	"testing"
)

func TestRegistryAndRoundTrip(t *testing.T) {
	names := AllSchemaNames()
	if len(names) != 102 {
		t.Fatalf("expected 102 registered Avro schemas, got %d", len(names))
	}
	for _, name := range names {
		rec, ok := NewBySchemaName(name)
		if !ok || rec == nil {
			t.Fatalf("registry lookup failed for %s", name)
		}
		if rec.SchemaName() != name {
			t.Fatalf("schema name mismatch: want %s got %s", name, rec.SchemaName())
		}
	}

	msg := MessageV1{
		ID:             1,
		Source:         "loan",
		Type:           "LoanApprovedBusinessEvent",
		Category:       "LOAN",
		CreatedAt:      "2026-12-28T15:00:00",
		BusinessDate:   "2026-12-28",
		TenantID:       "default",
		IdempotencyKey: "loan-1-approved",
		Dataschema:     (LoanAccountDataV1{}).SchemaName(),
		Data:           []byte(`{"id":1}`),
	}
	raw, err := json.Marshal(msg)
	if err != nil {
		t.Fatal(err)
	}
	var decoded MessageV1
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.ID != 1 || decoded.Dataschema != "org.apache.fineract.avro.loan.v1.LoanAccountDataV1" {
		t.Fatalf("unexpected decoded MessageV1: %+v", decoded)
	}

	// Ensure exact decimal string preservation on generated bigdecimal fields.
	amt := "123456789.12345678"
	la := LoanAmountDataV1{PrincipalAmount: &amt}
	b, err := json.Marshal(la)
	if err != nil {
		t.Fatal(err)
	}
	var la2 LoanAmountDataV1
	if err := json.Unmarshal(b, &la2); err != nil {
		t.Fatal(err)
	}
	if la2.PrincipalAmount == nil || *la2.PrincipalAmount != amt {
		t.Fatalf("expected exact decimal %s, got %v", amt, la2.PrincipalAmount)
	}
}
