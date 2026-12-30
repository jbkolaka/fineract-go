package mapper

import (
	"fmt"
	"strings"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/businessdate/data/api"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/businessdate/data/service"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/businessdate/domain"
	"github.com/jbkolaka/fineract-go/fineract-common/internal/validation/constraints"
)

type BusinessDateMapper struct{}

func (BusinessDateMapper) MapEntity(source *domain.BusinessDate) service.BusinessDateDTO {
	if source == nil {
		return service.BusinessDateDTO{}
	}
	return service.BusinessDateDTO{
		Description: source.Type.Description(),
		Type:        source.Type,
		Date:        dateOnly(source.Date),
	}
}

func (m BusinessDateMapper) MapEntities(sources []domain.BusinessDate) []service.BusinessDateDTO {
	result := make([]service.BusinessDateDTO, 0, len(sources))
	for i := range sources {
		result = append(result, m.MapEntity(&sources[i]))
	}
	return result
}

func (BusinessDateMapper) MapUpdateRequest(source *api.BusinessDateUpdateRequest) (service.BusinessDateDTO, error) {
	if source == nil {
		return service.BusinessDateDTO{}, fmt.Errorf("business date update request is nil")
	}

	var validationErrors []core.ApiParameterError
	if strings.TrimSpace(source.DateFormat) == "" {
		validationErrors = append(validationErrors, core.ParameterError(
			"org.apache.fineract.businessdate.date-format.not-blank", "Date format must not be blank.", "dateFormat"))
	} else if !constraints.IsValidDateTimePattern(source.DateFormat) {
		validationErrors = append(validationErrors, core.ParameterError(
			"org.apache.fineract.validation.date-format", "Date format pattern is invalid.", "dateFormat"))
	}

	dateType, typeOK := domain.BusinessDateTypeFromString(strings.ToUpper(strings.TrimSpace(source.Type)))
	if strings.TrimSpace(source.Type) == "" || !typeOK {
		validationErrors = append(validationErrors, core.ParameterError(
			"org.apache.fineract.businessdate.type.invalid", "Business date type is invalid.", "type"))
	}
	if strings.TrimSpace(source.Date) == "" {
		validationErrors = append(validationErrors, core.ParameterError(
			"org.apache.fineract.businessdate.date.not-blank", "Date must not be blank.", "date"))
	}
	if strings.TrimSpace(source.Locale) == "" || !constraints.IsValidLocale(source.Locale) {
		validationErrors = append(validationErrors, core.ParameterError(
			"org.apache.fineract.businessdate.locale.not-blank", "Locale is invalid or blank.", "locale"))
	}

	var parsedDate time.Time
	if len(validationErrors) == 0 {
		var err error
		parsedDate, err = constraints.ParseLocalDate(source.Date, source.DateFormat, source.Locale)
		if err != nil {
			validationErrors = append(validationErrors, core.ParameterError(
				"org.apache.fineract.validation.local-date", "Date does not match the specified format.", "date", source.Date))
		}
	}
	if len(validationErrors) != 0 {
		return service.BusinessDateDTO{}, &core.PlatformApiDataValidationException{Errors: validationErrors}
	}
	return service.BusinessDateDTO{Type: dateType, Description: dateType.Description(), Date: dateOnly(parsedDate)}, nil
}

func (BusinessDateMapper) MapFetchResponse(source service.BusinessDateDTO) api.BusinessDateResponse {
	return api.BusinessDateResponse{
		Description: source.Description,
		Type:        source.Type,
		Date:        api.LocalDateFromTime(source.Date),
	}
}

func (m BusinessDateMapper) MapFetchResponses(sources []service.BusinessDateDTO) []api.BusinessDateResponse {
	result := make([]api.BusinessDateResponse, 0, len(sources))
	for _, source := range sources {
		result = append(result, m.MapFetchResponse(source))
	}
	return result
}

func (BusinessDateMapper) MapUpdateResponse(source service.BusinessDateDTO) api.BusinessDateUpdateResponse {
	changes := make(map[domain.BusinessDateType]api.LocalDate, len(source.Changes))
	for dateType, date := range source.Changes {
		changes[dateType] = api.LocalDateFromTime(date)
	}
	if len(changes) == 0 {
		changes = nil
	}
	return api.BusinessDateUpdateResponse{
		Description: source.Description,
		Type:        source.Type,
		Date:        api.LocalDateFromTime(source.Date),
		Changes:     changes,
	}
}

func dateOnly(date time.Time) time.Time {
	return time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
}
