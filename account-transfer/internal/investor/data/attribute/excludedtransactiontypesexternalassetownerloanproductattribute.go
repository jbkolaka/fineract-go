package attribute

import (
	"strings"

	loandomain "github.com/jbkolaka/fineract-go/loan/pkg/portfolio/loanaccount/domain"
)

// ExcludedTransactionTypesExternalAssetOwnerLoanProductAttribute is a multi-value
// attribute holding the loan transaction types that must be kept out of external
// asset owner accounting and reporting. The value is a comma-separated list of
// LoanTransactionType names.
//
// This cannot be modelled as an enum the way SettlementModelExternalAssetOwnerLoanProductAttribute
// is, because the allowed values are the constants of another enum and any
// combination of them is a valid attribute value.
type ExcludedTransactionTypesExternalAssetOwnerLoanProductAttribute struct{}

const ExcludedTransactionTypesAttributeKey = "EXCLUDED_TRANSACTION_TYPES"

const excludedTransactionTypesSeparator = ","

func (e *ExcludedTransactionTypesExternalAssetOwnerLoanProductAttribute) AttributeKey() string {
	return ExcludedTransactionTypesAttributeKey
}

func (e *ExcludedTransactionTypesExternalAssetOwnerLoanProductAttribute) AttributeValue() string {
	return ""
}

func (e *ExcludedTransactionTypesExternalAssetOwnerLoanProductAttribute) AttributeValues() []string {
	return excludedTransactionTypeValues()
}

func (e *ExcludedTransactionTypesExternalAssetOwnerLoanProductAttribute) Validate(attributeValue string) bool {
	if strings.TrimSpace(attributeValue) == "" {
		return false
	}
	allowedValues := excludedTransactionTypeValues()
	allowed := make(map[string]struct{}, len(allowedValues))
	for _, v := range allowedValues {
		allowed[v] = struct{}{}
	}
	seenValues := make(map[string]struct{})
	for _, token := range strings.Split(attributeValue, excludedTransactionTypesSeparator) {
		normalizedToken := normalizeToken(token)
		if _, ok := allowed[normalizedToken]; !ok {
			return false
		}
		if _, duplicate := seenValues[normalizedToken]; duplicate {
			return false
		}
		seenValues[normalizedToken] = struct{}{}
	}
	return true
}

func (e *ExcludedTransactionTypesExternalAssetOwnerLoanProductAttribute) IsMultiValue() bool {
	return true
}

func (e *ExcludedTransactionTypesExternalAssetOwnerLoanProductAttribute) Normalize(attributeValue string) string {
	tokens := strings.Split(attributeValue, excludedTransactionTypesSeparator)
	normalizedTokens := make([]string, 0, len(tokens))
	for _, token := range tokens {
		normalizedTokens = append(normalizedTokens, normalizeToken(token))
	}
	return strings.Join(normalizedTokens, excludedTransactionTypesSeparator)
}

// ContainsType tells whether the given loan transaction type is listed in an
// already persisted attribute value. Tolerant by design: the stored value is
// re-normalised rather than assumed canonical, because rows can also arrive
// through SQL or a migration, and tokens that do not resolve to a
// LoanTransactionType are ignored instead of failing. This runs on the journal
// entry and external event paths, where throwing would roll back the surrounding
// loan operation.
func ContainsExcludedTransactionType(attributeValue string, transactionType *loandomain.LoanTransactionType) bool {
	if strings.TrimSpace(attributeValue) == "" || transactionType == nil {
		return false
	}
	for _, token := range strings.Split(attributeValue, excludedTransactionTypesSeparator) {
		if transactionType.Name() == normalizeToken(token) {
			return true
		}
	}
	return false
}

func excludedTransactionTypeValues() []string {
	all := loandomain.LoanTransactionTypeValues()
	values := make([]string, 0, len(all))
	for _, t := range all {
		if t != loandomain.LoanTransactionTypeInvalid {
			values = append(values, t.Name())
		}
	}
	return values
}

func normalizeToken(token string) string {
	return strings.TrimSpace(token)
}
