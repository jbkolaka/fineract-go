package condition

import "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/boot"

// FineractLiquibaseOnlyApplicationCondition matches when the liquibase-only
// profile is active.
type FineractLiquibaseOnlyApplicationCondition struct {
	activeProfiles []string
}

func NewFineractLiquibaseOnlyApplicationCondition(activeProfiles []string) *FineractLiquibaseOnlyApplicationCondition {
	return &FineractLiquibaseOnlyApplicationCondition{activeProfiles: activeProfiles}
}

func (c *FineractLiquibaseOnlyApplicationCondition) Matches() bool {
	for _, profile := range c.activeProfiles {
		if profile == boot.FineractProfilesLiquibaseOnly {
			return true
		}
	}
	return false
}
