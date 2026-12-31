package coredomain

import (
	userservice "github.com/jbkolaka/fineract-go/fineract-common/internal/useradministration/service"
)

// AuditorAwareImpl provides the current auditor (user id) for auditing.
type AuditorAwareImpl struct{}

func NewAuditorAwareImpl() *AuditorAwareImpl {
	return &AuditorAwareImpl{}
}

// GetCurrentAuditor returns the super user id when no authenticated AppUser
// principal is available.
func (a *AuditorAwareImpl) GetCurrentAuditor() (*int64, error) {
	return a.retrieveSuperUser()
}

func (a *AuditorAwareImpl) retrieveSuperUser() (*int64, error) {
	// TODO change to SYSTEM_USER_ID and add rights
	adminUserID := userservice.AdminUserID
	return &adminUserID, nil
}
