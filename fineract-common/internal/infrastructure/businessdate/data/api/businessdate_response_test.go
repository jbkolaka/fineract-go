package api

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/businessdate/domain"
)

func TestBusinessDateResponseUsesFineractDateArrayAndEnumName(t *testing.T) {
	response := BusinessDateResponse{
		Description: "Business Date",
		Type:        domain.BusinessDateTypeBusinessDate,
		Date:        LocalDateFromTime(time.Date(2025, time.May, 12, 0, 0, 0, 0, time.UTC)),
	}
	encoded, err := json.Marshal(response)
	if err != nil {
		t.Fatal(err)
	}
	const want = `{"description":"Business Date","type":"BUSINESS_DATE","date":[2025,5,12]}`
	if string(encoded) != want {
		t.Fatalf("got %s, want %s", encoded, want)
	}
}
