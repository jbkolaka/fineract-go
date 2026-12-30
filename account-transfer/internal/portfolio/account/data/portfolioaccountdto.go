package data

// PortfolioAccountDTO mirrors org.apache.fineract.portfolio.account.data.PortfolioAccountDTO.
type PortfolioAccountDTO struct {
	AccountTypeID            *int
	ClientID                 *int64
	GroupID                  *int64
	CurrencyCode             *string
	AccountStatus            []int64
	DepositType              *int
	ExcludeOverDraftAccounts bool
}

func (p *PortfolioAccountDTO) GetAccountTypeId() *int { return p.AccountTypeID }
func (p *PortfolioAccountDTO) GetClientID() *int64    { return p.ClientID }
func (p *PortfolioAccountDTO) GetCurrencyCode() *string {
	if p.CurrencyCode == nil {
		return nil
	}
	v := *p.CurrencyCode
	return &v
}
func (p *PortfolioAccountDTO) GetAccountStatus() []int64 { return p.AccountStatus }
func (p *PortfolioAccountDTO) GetFirstAccountStatus() int64 {
	if len(p.AccountStatus) == 0 {
		return 0
	}
	return p.AccountStatus[0]
}
func (p *PortfolioAccountDTO) GetDepositType() *int             { return p.DepositType }
func (p *PortfolioAccountDTO) IsExcludeOverDraftAccounts() bool { return p.ExcludeOverDraftAccounts }
func (p *PortfolioAccountDTO) GetGroupID() *int64               { return p.GroupID }
func (p *PortfolioAccountDTO) SetGroupID(g *int64)              { p.GroupID = g }
