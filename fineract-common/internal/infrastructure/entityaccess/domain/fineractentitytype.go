package domain

type FineractEntityType struct {
	Type        string
	Description string
	TableName   string
}

var (
	EntityTypeOffice = &FineractEntityType{
		Type:        "office",
		Description: "Offices",
		TableName:   "m_office",
	}
	EntityTypeLoanProduct = &FineractEntityType{
		Type:        "loan_product",
		Description: "Loan Products",
		TableName:   "m_product_loan",
	}
	EntityTypeSavingsProduct = &FineractEntityType{
		Type:        "savings_product",
		Description: "Savings Product",
		TableName:   "m_savings_product",
	}
	EntityTypeCharge = &FineractEntityType{
		Type:        "charge",
		Description: "Fees/Charges",
		TableName:   "m_charge",
	}
	EntityTypeShareProduct = &FineractEntityType{
		Type:        "shares_product",
		Description: "Shares Product",
		TableName:   "m_share_product",
	}
)

func GetFineractEntityType(entityType string) *FineractEntityType {
	switch entityType {
	case EntityTypeOffice.Type:
		return EntityTypeOffice
	case EntityTypeLoanProduct.Type:
		return EntityTypeLoanProduct
	case EntityTypeSavingsProduct.Type:
		return EntityTypeSavingsProduct
	case EntityTypeCharge.Type:
		return EntityTypeCharge
	case EntityTypeShareProduct.Type:
		return EntityTypeShareProduct
	default:
		return nil
	}
}
