// Source: fineract-core/src/main/java/org/apache/fineract/infrastructure/core/service/SearchParameters.java
package service

import "strings"

// SearchParameters mirrors org.apache.fineract.infrastructure.core.service.SearchParameters.
type SearchParameters struct {
	OfficeID            *int64
	ExternalID          string
	Name                string
	Hierarchy           string
	Firstname           string
	Lastname            string
	Status              string
	Offset              *int
	Limit               *int
	OrderBy             string
	SortOrder           string
	AccountNo           string
	CurrencyCode        string
	StaffID             *int64
	LoanID              *int64
	ClientID            *int64
	SavingsID           *int64
	OrphansOnly         bool
	ProvisioningEntryID *int64
	ProductID           *int64
	CategoryID          *int64
	LegalForm           *int
}

// DefaultPageLimit and MaxPageLimit are page size bounds.
const (
	DefaultPageLimit = 10
	MaxPageLimit     = 100
)

// PageLimit returns the effective page limit.
func PageLimit(limit *int) int {
	if limit == nil {
		return DefaultPageLimit
	}
	if *limit <= 0 || *limit > MaxPageLimit {
		return MaxPageLimit
	}
	return *limit
}

func (s *SearchParameters) GetOrderBy() string { return s.OrderBy }
func (s *SearchParameters) GetSortOrder() string { return s.SortOrder }
func (s *SearchParameters) GetLimit() *int {
	if s.Limit == nil {
		v := DefaultPageLimit
		return &v
	}
	if *s.Limit > 0 {
		return s.Limit
	}
	return nil
}
func (s *SearchParameters) GetOrphansOnly() bool { return s.OrphansOnly }
func (s *SearchParameters) HasOrderBy() bool      { return strings.TrimSpace(s.OrderBy) != "" }
func (s *SearchParameters) HasSortOrder() bool    { return strings.TrimSpace(s.SortOrder) != "" }
func (s *SearchParameters) HasOfficeID() bool     { return s.OfficeID != nil && *s.OfficeID != 0 }
func (s *SearchParameters) HasCurrencyCode() bool { return strings.TrimSpace(s.CurrencyCode) != "" }
func (s *SearchParameters) HasLimit() bool        { return s.Limit != nil && *s.Limit > 0 }
func (s *SearchParameters) HasOffset() bool       { return s.Offset != nil }
func (s *SearchParameters) HasHierarchy() bool    { return strings.TrimSpace(s.Hierarchy) != "" }
func (s *SearchParameters) HasStaffID() bool     { return s.StaffID != nil && *s.StaffID != 0 }
func (s *SearchParameters) HasLoanID() bool      { return s.LoanID != nil && *s.LoanID != 0 }
func (s *SearchParameters) HasSavingsID() bool   { return s.SavingsID != nil && *s.SavingsID != 0 }
func (s *SearchParameters) HasProductID() bool   { return s.ProductID != nil && *s.ProductID != 0 }
func (s *SearchParameters) HasCategoryID() bool  { return s.CategoryID != nil && *s.CategoryID != 0 }
func (s *SearchParameters) IsPerson() bool       { return s.LegalForm != nil && *s.LegalForm == 1 }
func (s *SearchParameters) IsEntity() bool       { return s.LegalForm != nil && *s.LegalForm == 2 }
func (s *SearchParameters) HasLegalForm() bool   { return s.LegalForm != nil }