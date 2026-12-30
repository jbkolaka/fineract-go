package data

// CurrencyData mirrors org.apache.fineract.organisation.monetary.data.CurrencyData.
type CurrencyData struct {
	Code          string `json:"code"`
	Name          string `json:"name,omitempty"`
	DecimalPlaces int    `json:"decimalPlaces"`
	InMultiplesOf *int   `json:"inMultiplesOf,omitempty"`
	DisplaySymbol string `json:"displaySymbol,omitempty"`
	NameCode      string `json:"nameCode,omitempty"`
}

// PortfolioAccountData mirrors org.apache.fineract.portfolio.account.data.PortfolioAccountData.
type PortfolioAccountData struct {
	ID               *int64        `json:"id,omitempty"`
	AccountNo        string        `json:"accountNo,omitempty"`
	ExternalID       *string       `json:"externalId,omitempty"`
	GroupID          *int64        `json:"groupId,omitempty"`
	GroupName        string        `json:"groupName,omitempty"`
	ClientID         *int64        `json:"clientId,omitempty"`
	ClientName       string        `json:"clientName,omitempty"`
	ProductID        *int64        `json:"productId,omitempty"`
	ProductName      string        `json:"productName,omitempty"`
	FieldOfficerID   *int64        `json:"fieldOfficerId,omitempty"`
	FieldOfficerName string        `json:"fieldOfficerName,omitempty"`
	Currency         *CurrencyData `json:"currency,omitempty"`
	AmtForTransfer   *float64      `json:"amtForTransfer,omitempty"`
}

func (p *PortfolioAccountData) GetCurrencyCodeFromCurrency() *string {
	if p == nil || p.Currency == nil {
		return nil
	}
	v := p.Currency.Code
	return &v
}
