package service

import (
	investordomain "github.com/jbkolaka/fineract-go/account-transfer/internal/investor/domain"
)

// ExternalAssetOwnerHelper provides helpers for external asset owners.
type ExternalAssetOwnerHelper struct {
	repository investordomain.ExternalAssetOwnerRepository
}

func NewExternalAssetOwnerHelper(repository investordomain.ExternalAssetOwnerRepository) *ExternalAssetOwnerHelper {
	return &ExternalAssetOwnerHelper{repository: repository}
}

// FindOrCreateID returns the ID of the external asset owner with the given
// external ID, creating it if it does not exist.
//
// In Java this is annotated with @Transactional(propagation = REQUIRES_NEW) to
// isolate the INSERT in a separate transaction and persistence context, so a
// constraint violation does not corrupt the caller's session. In Go the
// transaction boundary is managed by the caller (e.g. a separate tx/connection),
// so it is not represented here.
func (h *ExternalAssetOwnerHelper) FindOrCreateID(externalID *coredomain.ExternalID) (int64, error) {
	id, err := h.repository.FindIDByExternalID(externalID)
	if err != nil {
		return 0, err
	}
	if id != nil {
		return *id, nil
	}
	owner := &investordomain.ExternalAssetOwner{}
	owner.SetExternalID(externalID)
	saved, err := h.repository.SaveAndFlush(owner)
	if err != nil {
		return 0, err
	}
	return saved.ID, nil
}
