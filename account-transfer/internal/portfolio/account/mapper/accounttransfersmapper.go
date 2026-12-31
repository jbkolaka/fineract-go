// Source: fineract-account-transfer/src/main/java/org/apache/fineract/portfolio/account/mapper/AccountTransfersMapper.java
package mapper

import (
	"database/sql"
	"time"

	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account"
	"github.com/jbkolaka/fineract-go/account-transfer/internal/portfolio/account/data"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

// AccountTransferSchema is the SQL projection for account transfer rows.
const AccountTransferSchema = `att.id as id, att.is_reversed as isReversed,
att.transaction_date as transferDate, att.transaction_time as transferTime,
att.transaction_time_offset as transferTimeOffset, att.amount as transferAmount,
att.description as transferDescription,
att.currency_code as currencyCode, att.currency_digits as currencyDigits,
att.currency_multiplesof as inMultiplesOf,
curr.name as currencyName, curr.internationalized_name_code as currencyNameCode,
curr.display_symbol as currencyDisplaySymbol,
fromoff.id as fromOfficeId, fromoff.name as fromOfficeName,
tooff.id as toOfficeId, tooff.name as toOfficeName,
fromclient.id as fromClientId, fromclient.display_name as fromClientName,
toclient.id as toClientId, toclient.display_name as toClientName,
fromsavacc.id as fromSavingsAccountId, fromsavacc.account_no as fromSavingsAccountNo,
fromloanacc.id as fromLoanAccountId, fromloanacc.account_no as fromLoanAccountNo,
tosavacc.id as toSavingsAccountId, tosavacc.account_no as toSavingsAccountNo,
toloanacc.id as toLoanAccountId, toloanacc.account_no as toLoanAccountNo,
fromsavtran.id as fromSavingsAccountTransactionId,
fromsavtran.transaction_type_enum as fromSavingsAccountTransactionType,
tosavtran.id as toSavingsAccountTransactionId,
tosavtran.transaction_type_enum as toSavingsAccountTransactionType,
pd.id as paymentDetailId, pd.payment_type_id as paymentTypeId,
pt.value as paymentTypeName, pd.account_number as accountNumber,
pd.check_number as checkNumber, pd.routing_code as routingCode,
pd.receipt_number as receiptNumber, pd.bank_number as bankNumber
 FROM m_account_transfer_transaction att
left join m_account_transfer_details atd on atd.id = att.account_transfer_details_id
left join m_payment_detail pd on pd.id = att.payment_detail_id
left join m_payment_type pt on pt.id = pd.payment_type_id
join m_currency curr on curr.code = att.currency_code
join m_office fromoff on fromoff.id = atd.from_office_id
join m_office tooff on tooff.id = atd.to_office_id
join m_client fromclient on fromclient.id = atd.from_client_id
join m_client toclient on toclient.id = atd.to_client_id
left join m_savings_account fromsavacc on fromsavacc.id = atd.from_savings_account_id
left join m_loan fromloanacc on fromloanacc.id = atd.from_loan_account_id
left join m_savings_account tosavacc on tosavacc.id = atd.to_savings_account_id
left join m_loan toloanacc on toloanacc.id = atd.to_loan_account_id
left join m_savings_account_transaction fromsavtran on fromsavtran.id = att.from_savings_transaction_id
left join m_savings_account_transaction tosavtran on tosavtran.id = att.to_savings_transaction_id
left join m_loan_transaction fromloantran on fromloantran.id = att.from_savings_transaction_id
left join m_loan_transaction toloantran on toloantran.id = att.to_savings_transaction_id `

// AccountTransfersMapper mirrors org.apache.fineract.portfolio.account.mapper.AccountTransfersMapper.
type AccountTransfersMapper struct{}

// NewAccountTransfersMapper returns a new AccountTransfersMapper.
func NewAccountTransfersMapper() *AccountTransfersMapper {
	return &AccountTransfersMapper{}
}

// Schema returns the SQL SELECT/JOIN fragment for account transfer queries.
func (m *AccountTransfersMapper) Schema() string {
	return AccountTransferSchema
}

// AccountTransferRow captures the scanned columns produced by AccountTransferSchema.
type AccountTransferRow struct {
	ID                                int64
	Reversed                          bool
	TransferDate                      sql.NullTime
	TransferTime                      sql.NullTime
	TransferTimeOffset                sql.NullInt64
	TransferAmount                    sql.NullFloat64
	TransferDescription               sql.NullString
	CurrencyCode                      sql.NullString
	CurrencyName                      sql.NullString
	CurrencyNameCode                  sql.NullString
	CurrencyDisplaySymbol             sql.NullString
	CurrencyDigits                    sql.NullInt64
	InMultiplesOf                     sql.NullInt64
	FromOfficeID                      sql.NullInt64
	FromOfficeName                    sql.NullString
	ToOfficeID                        sql.NullInt64
	ToOfficeName                      sql.NullString
	FromClientID                      sql.NullInt64
	FromClientName                    sql.NullString
	ToClientID                        sql.NullInt64
	ToClientName                      sql.NullString
	FromSavingsAccountID              sql.NullInt64
	FromSavingsAccountNo              sql.NullString
	FromLoanAccountID                 sql.NullInt64
	FromLoanAccountNo                 sql.NullString
	ToSavingsAccountID                sql.NullInt64
	ToSavingsAccountNo                sql.NullString
	ToLoanAccountID                   sql.NullInt64
	ToLoanAccountNo                   sql.NullString
	FromSavingsAccountTransactionID   sql.NullInt64
	FromSavingsAccountTransactionType sql.NullInt64
	ToSavingsAccountTransactionID     sql.NullInt64
	ToSavingsAccountTransactionType   sql.NullInt64
	PaymentDetailID                   sql.NullInt64
	PaymentTypeID                     sql.NullInt64
	PaymentTypeName                   sql.NullString
	AccountNumber                     sql.NullString
	CheckNumber                       sql.NullString
	RoutingCode                       sql.NullString
	ReceiptNumber                     sql.NullString
	BankNumber                        sql.NullString
}

// MapRow maps a scanned AccountTransferRow into an AccountTransferData value.
func (m *AccountTransfersMapper) MapRow(row AccountTransferRow) data.AccountTransferData {
	id := row.ID
	reversed := row.Reversed
	out := data.AccountTransferData{
		ID:       &id,
		Reversed: &reversed,
	}
	if row.TransferDate.Valid {
		t := row.TransferDate.Time
		out.TransferDate = &t
	}
	if row.TransferTime.Valid {
		t := row.TransferTime.Time
		if row.TransferTimeOffset.Valid {
			loc := time.FixedZone("", int(row.TransferTimeOffset.Int64))
			t = time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), loc)
		}
		out.TransferTime = &t
	}
	if row.TransferAmount.Valid {
		amt := row.TransferAmount.Float64
		out.TransferAmount = &amt
	}
	if row.TransferDescription.Valid {
		desc := row.TransferDescription.String
		out.TransferDescription = &desc
	}
	if row.CurrencyCode.Valid {
		curr := &data.CurrencyData{
			Code:          row.CurrencyCode.String,
			Name:          row.CurrencyName.String,
			DecimalPlaces: int(row.CurrencyDigits.Int64),
			DisplaySymbol: row.CurrencyDisplaySymbol.String,
			NameCode:      row.CurrencyNameCode.String,
		}
		if row.InMultiplesOf.Valid {
			im := int(row.InMultiplesOf.Int64)
			curr.InMultiplesOf = &im
		}
		out.Currency = curr
	}
	if row.FromOfficeID.Valid {
		oid := row.FromOfficeID.Int64
		out.FromOffice = &data.OfficeData{ID: &oid, Name: row.FromOfficeName.String}
	}
	if row.ToOfficeID.Valid {
		oid := row.ToOfficeID.Int64
		out.ToOffice = &data.OfficeData{ID: &oid, Name: row.ToOfficeName.String}
	}
	if row.FromClientID.Valid {
		cid := row.FromClientID.Int64
		var oid *int64
		if row.FromOfficeID.Valid {
			v := row.FromOfficeID.Int64
			oid = &v
		}
		out.FromClient = &data.ClientData{ID: &cid, DisplayName: row.FromClientName.String, OfficeID: oid, OfficeName: row.FromOfficeName.String}
	}
	if row.ToClientID.Valid {
		cid := row.ToClientID.Int64
		var oid *int64
		if row.ToOfficeID.Valid {
			v := row.ToOfficeID.Int64
			oid = &v
		}
		out.ToClient = &data.ClientData{ID: &cid, DisplayName: row.ToClientName.String, OfficeID: oid, OfficeName: row.ToOfficeName.String}
	}
	if row.FromSavingsAccountID.Valid {
		aid := row.FromSavingsAccountID.Int64
		out.FromAccount = &data.PortfolioAccountData{ID: &aid, AccountNo: row.FromSavingsAccountNo.String}
		out.FromAccountType = accountTypeEnum(account.PortfolioAccountTypeSavings)
	} else if row.FromLoanAccountID.Valid {
		aid := row.FromLoanAccountID.Int64
		out.FromAccount = &data.PortfolioAccountData{ID: &aid, AccountNo: row.FromLoanAccountNo.String}
		out.FromAccountType = accountTypeEnum(account.PortfolioAccountTypeLoan)
	}
	if row.PaymentDetailID.Valid {
		pid := row.PaymentDetailID.Int64
		out.PaymentDetailData = &data.PaymentDetailData{
			ID:            &pid,
			PaymentType:   nullStringPtr(row.PaymentTypeName),
			AccountNumber: nullStringPtr(row.AccountNumber),
			CheckNumber:   nullStringPtr(row.CheckNumber),
			RoutingCode:   nullStringPtr(row.RoutingCode),
			ReceiptNumber: nullStringPtr(row.ReceiptNumber),
			BankNumber:    nullStringPtr(row.BankNumber),
		}
	}
	if row.ToSavingsAccountID.Valid {
		aid := row.ToSavingsAccountID.Int64
		out.ToAccount = &data.PortfolioAccountData{ID: &aid, AccountNo: row.ToSavingsAccountNo.String}
		out.ToAccountType = accountTypeEnum(account.PortfolioAccountTypeSavings)
	} else if row.ToLoanAccountID.Valid {
		aid := row.ToLoanAccountID.Int64
		out.ToAccount = &data.PortfolioAccountData{ID: &aid, AccountNo: row.ToLoanAccountNo.String}
		out.ToAccountType = accountTypeEnum(account.PortfolioAccountTypeLoan)
	}
	return out
}

func accountTypeEnum(t account.PortfolioAccountType) *core.EnumOptionData {
	return &core.EnumOptionData{
		ID:    int64(t.Value()),
		Code:  t.Code(),
		Value: t.Code(),
	}
}

func nullStringPtr(ns sql.NullString) *string {
	if !ns.Valid {
		return nil
	}
	v := ns.String
	return &v
}
