package exception

import "fmt"

type NotOfficeSpecificProductError struct {
	AbstractPlatformDomainRuleError
}

func NewNotOfficeSpecificProductError(productID, officeID int64) *NotOfficeSpecificProductError {
	return &NotOfficeSpecificProductError{
		AbstractPlatformDomainRuleError: AbstractPlatformDomainRuleError{
			GlobalisationMessageCode: "error.msg.office.product.not.found",
			DefaultUserMessage:       fmt.Sprintf("Product with productId %d not office Specific Product in offfice with officeId", productID),
			DefaultUserMessageArgs:   []any{officeID},
		},
	}
}
