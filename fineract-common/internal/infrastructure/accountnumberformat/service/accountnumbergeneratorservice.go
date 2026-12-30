package service

import (
	accountnumberformatdomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/accountnumberformat/domain"
)

// AccountNumberGeneratorService generates account numbers by entity type.
type AccountNumberGeneratorService interface {
	Generate(entityType accountnumberformatdomain.EntityAccountType, entity interface{}, format *accountnumberformatdomain.AccountNumberFormat) (string, error)
}
