package domain

import (
	accountnumberformatexception "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/accountnumberformat/exception"
)

// AccountNumberFormatRepositoryWrapper wraps AccountNumberFormatRepository and
// implements AccountNumberFormatLookup.
type AccountNumberFormatRepositoryWrapper struct {
	repository AccountNumberFormatRepository
}

func NewAccountNumberFormatRepositoryWrapper(repository AccountNumberFormatRepository) *AccountNumberFormatRepositoryWrapper {
	return &AccountNumberFormatRepositoryWrapper{repository: repository}
}

var _ AccountNumberFormatLookup = (*AccountNumberFormatRepositoryWrapper)(nil)

func (w *AccountNumberFormatRepositoryWrapper) FindByAccountType(entityAccountType EntityAccountType) (*AccountNumberFormat, error) {
	return w.repository.FindOneByAccountTypeEnum(entityAccountType.Value())
}

func (w *AccountNumberFormatRepositoryWrapper) FindOneWithNotFoundDetection(id int64) (*AccountNumberFormat, error) {
	format, err := w.repository.FindByID(id)
	if err != nil {
		return nil, err
	}
	if format == nil {
		return nil, accountnumberformatexception.NewAccountNumberFormatNotFoundException(id)
	}
	return format, nil
}

func (w *AccountNumberFormatRepositoryWrapper) Save(accountNumberFormat *AccountNumberFormat) error {
	_, err := w.repository.Save(accountNumberFormat)
	return err
}

func (w *AccountNumberFormatRepositoryWrapper) SaveAndFlush(accountNumberFormat *AccountNumberFormat) error {
	_, err := w.repository.SaveAndFlush(accountNumberFormat)
	return err
}

func (w *AccountNumberFormatRepositoryWrapper) Delete(accountNumberFormat *AccountNumberFormat) error {
	return w.repository.Delete(accountNumberFormat)
}
