package domain

// AccountNumberFormatLookup looks up an AccountNumberFormat by entity type.
type AccountNumberFormatLookup interface {
	FindByAccountType(entityAccountType EntityAccountType) (*AccountNumberFormat, error)
}
