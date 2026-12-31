package condition

import finconfig "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/config"

// PropertiesCondition is the base for conditions that match based on the
// Fineract properties.
type PropertiesCondition interface {
	Matches() bool
}

// PropertiesConditionMatches loads the Fineract properties and delegates to the
// properties-based match function.
func PropertiesConditionMatches(properties *finconfig.FineractProperties, matches func(*finconfig.FineractProperties) bool) bool {
	return matches(properties)
}
