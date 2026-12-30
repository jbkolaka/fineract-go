package domain

// AccountTransferAssembler is a placeholder for the Java assembler.
type AccountTransferAssembler struct {
	AccountTransferDetailAssembler *AccountTransferDetailAssembler
}

func NewAccountTransferAssembler(detail *AccountTransferDetailAssembler) *AccountTransferAssembler {
	return &AccountTransferAssembler{AccountTransferDetailAssembler: detail}
}
