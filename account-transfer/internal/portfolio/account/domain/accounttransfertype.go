package domain

// AccountTransferType mirrors the Java enum.
type AccountTransferType int

const (
	AccountTransferTypeInvalid          AccountTransferType = 0
	AccountTransferTypeAccountTransfer  AccountTransferType = 1
	AccountTransferTypeLoanRepayment    AccountTransferType = 2
	AccountTransferTypeChargePayment    AccountTransferType = 3
	AccountTransferTypeInterestTransfer AccountTransferType = 4
	AccountTransferTypeLoanDownPayment  AccountTransferType = 5
)

func (a AccountTransferType) Value() int { return int(a) }

func (a AccountTransferType) Code() string {
	switch a {
	case AccountTransferTypeAccountTransfer:
		return "accountTransferType.account.transfer"
	case AccountTransferTypeLoanRepayment:
		return "accountTransferType.loan.repayment"
	case AccountTransferTypeChargePayment:
		return "accountTransferType.charge.payment"
	case AccountTransferTypeInterestTransfer:
		return "accountTransferType.interest.transfer"
	case AccountTransferTypeLoanDownPayment:
		return "accountTransferType.loan.downpayment"
	default:
		return "accountTransferType.invalid"
	}
}

func AccountTransferTypeFromInt(v int) AccountTransferType {
	switch v {
	case 1:
		return AccountTransferTypeAccountTransfer
	case 2:
		return AccountTransferTypeLoanRepayment
	case 3:
		return AccountTransferTypeChargePayment
	case 4:
		return AccountTransferTypeInterestTransfer
	case 5:
		return AccountTransferTypeLoanDownPayment
	default:
		return AccountTransferTypeInvalid
	}
}

func (a AccountTransferType) IsAccountTransfer() bool { return a == AccountTransferTypeAccountTransfer }
func (a AccountTransferType) IsLoanRepayment() bool   { return a == AccountTransferTypeLoanRepayment }
func (a AccountTransferType) IsChargePayment() bool   { return a == AccountTransferTypeChargePayment }
func (a AccountTransferType) IsInterestTransfer() bool {
	return a == AccountTransferTypeInterestTransfer
}
func (a AccountTransferType) IsLoanDownPayment() bool { return a == AccountTransferTypeLoanDownPayment }
