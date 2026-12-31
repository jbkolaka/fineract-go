package exception

import (
	"fmt"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

func NotFound(id int64) error {
	return &core.ResourceNotFoundException{
		GlobalisationMessageCode: "error.msg.glaccount.id.invalid",
		DefaultUserMessage:       fmt.Sprintf("General Ledger account with identifier %d does not exist ", id),
		Args:                     []any{id},
	}
}

func Duplicate(glCode string) error {
	return &core.PlatformDomainRuleException{
		GlobalisationMessageCode: "error.msg.glaccount.glcode.duplicate",
		DefaultUserMessage:       "General Ledger Account with GL code " + glCode + " is already present",
		Args:                     []any{glCode},
	}
}

func InvalidClassification(usage any) error {
	return &core.PlatformDomainRuleException{
		GlobalisationMessageCode: "error.msg.glaccount.usage.invalid",
		DefaultUserMessage:       fmt.Sprintf("The following COA usage is invalid: %v", usage),
	}
}

func InvalidParent(id int64) error {
	return &core.PlatformDomainRuleException{
		GlobalisationMessageCode: "error.msg.glaccount.parent.invalid",
		DefaultUserMessage:       fmt.Sprintf("The account with id %d is a 'Detail' account and cannot be used as a parent", id),
		Args:                     []any{id},
	}
}

func SameParentAndID(id, parentID int64) error {
	return &core.PlatformDomainRuleException{
		GlobalisationMessageCode: "error.msg.glaccount.id.and.parentid.must.not.same",
		DefaultUserMessage:       fmt.Sprintf("parentId:%d, id%d should not be same", parentID, id),
		Args:                     []any{id, parentID},
	}
}

func AttachedToProduct() error {
	return &core.PlatformDomainRuleException{
		GlobalisationMessageCode: "error.msg.glaccount.attached.to.product",
		DefaultUserMessage:       "General Ledger Account is already attached to product.",
	}
}

func InvalidDeleteTransactions(id int64) error {
	return &core.PlatformDomainRuleException{
		GlobalisationMessageCode: "error.msg.glaccount.glcode.invalid.delete.transactions.logged",
		DefaultUserMessage:       "This GL Account cannot be deleted as it has transactions logged against it",
		Args:                     []any{id},
	}
}

func InvalidDeleteHasChildren(id int64) error {
	return &core.PlatformDomainRuleException{
		GlobalisationMessageCode: "error.msg.glaccount.glcode.invalid.delete.has.children",
		DefaultUserMessage:       "Cannot delete this Header GL Account without first deleting or reassigning its children",
		Args:                     []any{id},
	}
}

func InvalidDeleteProductMapping(id int64) error {
	return &core.PlatformDomainRuleException{
		GlobalisationMessageCode: "error.msg.glaccount.glcode.invalid.delete.product.mapping",
		DefaultUserMessage:       "Cannot delete this GL Account as it is mapped to a Product",
		Args:                     []any{id},
	}
}

func InvalidUpdateTransactions(id int64) error {
	return &core.PlatformDomainRuleException{
		GlobalisationMessageCode: "error.msg.glaccount.glcode.invalid.update.transactions.logged",
		DefaultUserMessage:       "This (detail) GL Account cannot be updated as it already has transactions logged against it",
		Args:                     []any{id},
	}
}

func TagNotFound() error {
	return &core.ResourceNotFoundException{
		GlobalisationMessageCode: "error.msg.codevalue.id.invalid",
		DefaultUserMessage:       "A code value with the given id does not exist",
	}
}
