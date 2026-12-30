package api

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/businessdate/domain"
)

type LocalDate time.Time

func LocalDateFromTime(value time.Time) LocalDate {
	return LocalDate(time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC))
}

func (d LocalDate) Time() time.Time { return time.Time(d) }

func (d LocalDate) MarshalJSON() ([]byte, error) {
	value := time.Time(d)
	if value.IsZero() {
		return nil, fmt.Errorf("cannot serialize an unset local date")
	}
	return json.Marshal([3]int{value.Year(), int(value.Month()), value.Day()})
}

type BusinessDateResponse struct {
	Description string                  `json:"description"`
	Type        domain.BusinessDateType `json:"type"`
	Date        LocalDate               `json:"date"`
}
