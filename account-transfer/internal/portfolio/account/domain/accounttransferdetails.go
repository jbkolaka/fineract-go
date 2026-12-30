package domain

// AccountTransferDetails maps to the m_account_transfer_details table.
type AccountTransferDetails struct {
	ID                   int64  `db:"id" json:"id"`
	FromOfficeID         int64  `db:"from_office_id" json:"fromOfficeId"`
	FromClientID         int64  `db:"from_client_id" json:"fromClientId"`
	FromSavingsAccountID *int64 `db:"from_savings_account_id" json:"fromSavingsAccountId,omitempty"`
	FromLoanAccountID    *int64 `db:"from_loan_account_id" json:"fromLoanAccountId,omitempty"`
	ToOfficeID           int64  `db:"to_office_id" json:"toOfficeId"`
	ToClientID           int64  `db:"to_client_id" json:"toClientId"`
	ToSavingsAccountID   *int64 `db:"to_savings_account_id" json:"toSavingsAccountId,omitempty"`
	ToLoanAccountID      *int64 `db:"to_loan_account_id" json:"toLoanAccountId,omitempty"`
	TransferTypeValue    *int   `db:"transfer_type" json:"transferType,omitempty"`

	// Optional preloaded associations
	FromOffice                         *Office                             `db:"-" json:"fromOffice,omitempty"`
	FromClient                         *Client                             `db:"-" json:"fromClient,omitempty"`
	FromSavingsAccount                 *SavingsAccount                     `db:"-" json:"fromSavingsAccount,omitempty"`
	FromLoanAccount                    *Loan                               `db:"-" json:"fromLoanAccount,omitempty"`
	ToOffice                           *Office                             `db:"-" json:"toOffice,omitempty"`
	ToClient                           *Client                             `db:"-" json:"toClient,omitempty"`
	ToSavingsAccount                   *SavingsAccount                     `db:"-" json:"toSavingsAccount,omitempty"`
	ToLoanAccount                      *Loan                               `db:"-" json:"toLoanAccount,omitempty"`
	AccountTransferTransactions        []*AccountTransferTransaction       `db:"-" json:"accountTransferTransactions,omitempty"`
	AccountTransferStandingInstruction *AccountTransferStandingInstruction `db:"-" json:"accountTransferStandingInstruction,omitempty"`
}

func NewSavingsToSavingsTransfer(
	fromOffice *Office,
	fromClient *Client,
	fromSavingsAccount *SavingsAccount,
	toOffice *Office,
	toClient *Client,
	toSavingsAccount *SavingsAccount,
	transferType *int,
) *AccountTransferDetails {
	d := &AccountTransferDetails{
		FromOffice:         fromOffice,
		FromClient:         fromClient,
		FromSavingsAccount: fromSavingsAccount,
		ToOffice:           toOffice,
		ToClient:           toClient,
		ToSavingsAccount:   toSavingsAccount,
		TransferTypeValue:  transferType,
	}
	if fromOffice != nil {
		d.FromOfficeID = fromOffice.ID
	}
	if fromClient != nil {
		d.FromClientID = fromClient.ID
	}
	if fromSavingsAccount != nil {
		d.FromSavingsAccountID = &fromSavingsAccount.ID
	}
	if toOffice != nil {
		d.ToOfficeID = toOffice.ID
	}
	if toClient != nil {
		d.ToClientID = toClient.ID
	}
	if toSavingsAccount != nil {
		d.ToSavingsAccountID = &toSavingsAccount.ID
	}
	return d
}

func NewSavingsToLoanTransfer(
	fromOffice *Office,
	fromClient *Client,
	fromSavingsAccount *SavingsAccount,
	toOffice *Office,
	toClient *Client,
	toLoanAccount *Loan,
	transferType *int,
) *AccountTransferDetails {
	d := &AccountTransferDetails{
		FromOffice:         fromOffice,
		FromClient:         fromClient,
		FromSavingsAccount: fromSavingsAccount,
		ToOffice:           toOffice,
		ToClient:           toClient,
		ToLoanAccount:      toLoanAccount,
		TransferTypeValue:  transferType,
	}
	if fromOffice != nil {
		d.FromOfficeID = fromOffice.ID
	}
	if fromClient != nil {
		d.FromClientID = fromClient.ID
	}
	if fromSavingsAccount != nil {
		d.FromSavingsAccountID = &fromSavingsAccount.ID
	}
	if toOffice != nil {
		d.ToOfficeID = toOffice.ID
	}
	if toClient != nil {
		d.ToClientID = toClient.ID
	}
	if toLoanAccount != nil {
		d.ToLoanAccountID = &toLoanAccount.ID
	}
	return d
}

func NewLoanToSavingsTransfer(
	fromOffice *Office,
	fromClient *Client,
	fromLoanAccount *Loan,
	toOffice *Office,
	toClient *Client,
	toSavingsAccount *SavingsAccount,
	transferType *int,
) *AccountTransferDetails {
	d := &AccountTransferDetails{
		FromOffice:        fromOffice,
		FromClient:        fromClient,
		FromLoanAccount:   fromLoanAccount,
		ToOffice:          toOffice,
		ToClient:          toClient,
		ToSavingsAccount:  toSavingsAccount,
		TransferTypeValue: transferType,
	}
	if fromOffice != nil {
		d.FromOfficeID = fromOffice.ID
	}
	if fromClient != nil {
		d.FromClientID = fromClient.ID
	}
	if fromLoanAccount != nil {
		d.FromLoanAccountID = &fromLoanAccount.ID
	}
	if toOffice != nil {
		d.ToOfficeID = toOffice.ID
	}
	if toClient != nil {
		d.ToClientID = toClient.ID
	}
	if toSavingsAccount != nil {
		d.ToSavingsAccountID = &toSavingsAccount.ID
	}
	return d
}

func NewLoanToLoanTransfer(
	fromOffice *Office,
	fromClient *Client,
	fromLoanAccount *Loan,
	toOffice *Office,
	toClient *Client,
	toLoanAccount *Loan,
	transferType *int,
) *AccountTransferDetails {
	d := &AccountTransferDetails{
		FromOffice:        fromOffice,
		FromClient:        fromClient,
		FromLoanAccount:   fromLoanAccount,
		ToOffice:          toOffice,
		ToClient:          toClient,
		ToLoanAccount:     toLoanAccount,
		TransferTypeValue: transferType,
	}
	if fromOffice != nil {
		d.FromOfficeID = fromOffice.ID
	}
	if fromClient != nil {
		d.FromClientID = fromClient.ID
	}
	if fromLoanAccount != nil {
		d.FromLoanAccountID = &fromLoanAccount.ID
	}
	if toOffice != nil {
		d.ToOfficeID = toOffice.ID
	}
	if toClient != nil {
		d.ToClientID = toClient.ID
	}
	if toLoanAccount != nil {
		d.ToLoanAccountID = &toLoanAccount.ID
	}
	return d
}

func (d *AccountTransferDetails) AddAccountTransferTransaction(tx *AccountTransferTransaction) {
	if tx != nil {
		d.AccountTransferTransactions = append(d.AccountTransferTransactions, tx)
	}
}

func (d *AccountTransferDetails) UpdateAccountTransferStandingInstruction(instruction *AccountTransferStandingInstruction) {
	d.AccountTransferStandingInstruction = instruction
}

func (d *AccountTransferDetails) TransferType() *AccountTransferType {
	if d.TransferTypeValue == nil {
		return nil
	}
	v := AccountTransferTypeFromInt(*d.TransferTypeValue)
	return &v
}
