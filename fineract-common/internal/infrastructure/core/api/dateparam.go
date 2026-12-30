package api

import (
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/serialization"
)

const (
	FromDateParam = "fromDate"
	ToDateParam   = "toDate"
)

// DateParam parses dates sent as query parameters.
type DateParam struct {
	dateAsString string
}

func NewDateParam(dateStr string) *DateParam {
	return &DateParam{dateAsString: dateStr}
}

func (p *DateParam) GetDate(parameterName string, dateFormat DateFormat, localeAsString string) (*time.Time, error) {
	locale := serialization.LocaleFromString(localeAsString)
	return serialization.ConvertFrom(p.dateAsString, parameterName, dateFormat, locale)
}
