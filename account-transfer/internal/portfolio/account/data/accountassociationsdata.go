package data

// AccountAssociationsData mirrors org.apache.fineract.portfolio.account.data.AccountAssociationsData.
type AccountAssociationsData struct {
	ID            *int64                `json:"id,omitempty"`
	Account       *PortfolioAccountData `json:"account,omitempty"`
	LinkedAccount *PortfolioAccountData `json:"linkedAccount,omitempty"`
}

func (a AccountAssociationsData) LinkedAccountData() *PortfolioAccountData {
	return a.LinkedAccount
}
