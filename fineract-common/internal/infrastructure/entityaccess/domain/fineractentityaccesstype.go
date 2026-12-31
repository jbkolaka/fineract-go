package domain

type FineractEntityAccessType struct {
	Str string
}

func NewFineractEntityAccessType() *FineractEntityAccessType {
	return &FineractEntityAccessType{}
}

func (t *FineractEntityAccessType) SetStr(str string) *FineractEntityAccessType {
	t.Str = str
	return t
}

var (
	OfficeAccessToLoanProducts    = NewFineractEntityAccessType().SetStr("office_access_to_loan_products")
	OfficeAccessToSavingsProducts = NewFineractEntityAccessType().SetStr("office_access_to_savings_products")
	OfficeAccessToCharges         = NewFineractEntityAccessType().SetStr("office_access_to_fees/charges")
)

func GetFineractEntityAccessType(accessType string) *FineractEntityAccessType {
	switch accessType {
	case OfficeAccessToLoanProducts.Str:
		return OfficeAccessToLoanProducts
	case OfficeAccessToSavingsProducts.Str:
		return OfficeAccessToSavingsProducts
	case OfficeAccessToCharges.Str:
		return OfficeAccessToCharges
	default:
		return nil
	}
}
