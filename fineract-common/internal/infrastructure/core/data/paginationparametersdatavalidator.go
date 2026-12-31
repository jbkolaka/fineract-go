package data

import "strings"

var sortOrderValues = map[string]struct{}{
	"ASC":  {},
	"DESC": {},
}

// PaginationParametersDataValidator validates pagination parameters.
type PaginationParametersDataValidator struct{}

func NewPaginationParametersDataValidator() *PaginationParametersDataValidator {
	return &PaginationParametersDataValidator{}
}

func (v *PaginationParametersDataValidator) ValidateParameterValues(parameters *PaginationParameters, supportedOrderByValues map[string]struct{}, resourceName string) error {
	var dataValidationErrors []*APIParameterError
	orderBy := parameters.RequestedOrderBy()
	if parameters.HasOrderBy() {
		if _, ok := supportedOrderByValues[orderBy]; !ok {
			defaultUserMessage := "The orderBy value '" + orderBy + "' is not supported. The supported orderBy values are " + formatSet(supportedOrderByValues)
			error := APIParameterErrorParameterError(
				"validation.msg."+resourceName+".orderBy.value.is.not.supported", defaultUserMessage, "orderBy", orderBy,
				formatSet(supportedOrderByValues))
			dataValidationErrors = append(dataValidationErrors, error)
		}
	}

	sortOrder := parameters.RequestedSortOrder()
	if parameters.HasSortOrder() {
		if _, ok := sortOrderValues[strings.ToUpper(sortOrder)]; !ok {
			defaultUserMessage := "The sortOrder value '" + sortOrder + "' is not supported. The supported sortOrder values are " + formatSet(sortOrderValues)
			error := APIParameterErrorParameterError(
				"validation.msg."+resourceName+".sortOrder.value.is.not.supported", defaultUserMessage, "sortOrder", sortOrder,
				formatSet(sortOrderValues))
			dataValidationErrors = append(dataValidationErrors, error)
		}
	}
	return throwExceptionIfValidationWarningsExist(dataValidationErrors)
}

func formatSet(set map[string]struct{}) string {
	values := make([]string, 0, len(set))
	for v := range set {
		values = append(values, v)
	}
	return "[" + strings.Join(values, ", ") + "]"
}
