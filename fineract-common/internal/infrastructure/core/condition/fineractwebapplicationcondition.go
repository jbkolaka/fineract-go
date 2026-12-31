package condition

import "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/boot"

// FineractWebApplicationCondition matches when the web application mode is
// active (i.e. the liquibase-only profile is not active).
type FineractWebApplicationCondition struct {
	activeProfiles []string
}

func NewFineractWebApplicationCondition(activeProfiles []string) *FineractWebApplicationCondition {
	return &FineractWebApplicationCondition{activeProfiles: activeProfiles}
}

func (c *FineractWebApplicationCondition) Matches() bool {
	for _, profile := range c.activeProfiles {
		if profile == boot.FineractProfilesLiquibaseOnly {
			return false
		}
	}
	return true
}
