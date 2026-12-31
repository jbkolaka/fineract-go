package data

import (
	"regexp"
	"strings"
)

// DefaultPageLimit is the default page size when no limit is provided.
const DefaultPageLimit = 200
const MaxPageLimit = 1000

var orderByPattern = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_.]*$`)

func validateOrderBy(orderBy string) string {
	trimmed := strings.TrimSpace(orderBy)
	if orderByPattern.MatchString(trimmed) {
		return trimmed
	}
	return ""
}

func validateSortOrder(sortOrder string) string {
	upper := strings.ToUpper(strings.TrimSpace(sortOrder))
	if upper == "ASC" || upper == "DESC" {
		return upper
	}
	return ""
}

func throwExceptionIfValidationWarningsExist(dataValidationErrors []*APIParameterError) error {
	if len(dataValidationErrors) > 0 {
		return newPlatformAPIDataValidationException(
			"validation.msg.validation.errors.exist", "Validation errors exist.", dataValidationErrors)
	}
	return nil
}
