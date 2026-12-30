package domain

// AccountAssociationType mirrors the Java enum.
type AccountAssociationType int

const (
	AccountAssociationTypeInvalid          AccountAssociationType = 0
	AccountAssociationTypeLinkedAccount    AccountAssociationType = 1
	AccountAssociationTypeGuarantorAccount AccountAssociationType = 2
)

func (a AccountAssociationType) Value() int { return int(a) }

func (a AccountAssociationType) Code() string {
	switch a {
	case AccountAssociationTypeLinkedAccount:
		return "accountAssociationType.loan.account.association"
	case AccountAssociationTypeGuarantorAccount:
		return "accountAssociationType.guarantor.account.association"
	default:
		return "accountAssociationType.invalid"
	}
}

func AccountAssociationTypeFromInt(v int) AccountAssociationType {
	switch v {
	case 1:
		return AccountAssociationTypeLinkedAccount
	case 2:
		return AccountAssociationTypeGuarantorAccount
	default:
		return AccountAssociationTypeInvalid
	}
}

func (a AccountAssociationType) IsLinkedAccountAssociation() bool {
	return a == AccountAssociationTypeLinkedAccount
}

func (a AccountAssociationType) IsGuarantorAccountAssociation() bool {
	return a == AccountAssociationTypeGuarantorAccount
}
