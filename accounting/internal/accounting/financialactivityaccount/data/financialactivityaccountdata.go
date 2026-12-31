package data

import (
	glaccountdata "github.com/jbkolaka/fineract-go/accounting/internal/accounting/glaccount/data"
)

// FinancialActivityData mirrors org.apache.fineract.accounting.financialactivityaccount.data.FinancialActivityData.
type FinancialActivityData struct {
	ID                  int    `json:"id"`
	Name                string `json:"name"`
	MappedGLAccountType string `json:"mappedGLAccountType"`
}

// FinancialActivityAccountData mirrors FinancialActivityAccountData.
type FinancialActivityAccountData struct {
	ID                       *int64                                   `json:"id,omitempty"`
	FinancialActivityData    *FinancialActivityData                   `json:"financialActivityData,omitempty"`
	GlAccountData            *glaccountdata.GLAccountData             `json:"glAccountData,omitempty"`
	GlAccountOptions         map[string][]glaccountdata.GLAccountData `json:"glAccountOptions,omitempty"`
	FinancialActivityOptions []FinancialActivityData                  `json:"financialActivityOptions,omitempty"`
}

type FinancialActivityAccRequest struct {
	FinancialActivityID *int64 `json:"financialActivityId"`
	GlAccountID         *int64 `json:"glAccountId"`
}
