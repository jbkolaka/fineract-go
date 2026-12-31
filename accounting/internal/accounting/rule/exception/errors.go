package exception

import (
	"fmt"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

func NotFound(id int64) error {
	return &core.ResourceNotFoundException{
		GlobalisationMessageCode: "error.msg.accounting.rule.id.invalid",
		DefaultUserMessage:       fmt.Sprintf("Accounting Rule with identifier %d does not exist", id),
		Args:                     []any{id},
	}
}

func DuplicateName(name string) error {
	return &core.PlatformDomainRuleException{
		GlobalisationMessageCode: "error.msg.accounting.rule.duplicate",
		DefaultUserMessage:       "An accounting rule with the name " + name + " already exists" + name,
		Args:                     []any{name},
	}
}

func DuplicateTag() error {
	return &core.PlatformDomainRuleException{
		GlobalisationMessageCode: "error.msg.accounting.rule.tag.duplicate",
		DefaultUserMessage:       "The accounting rule already have the tags which you defined",
	}
}

func Data(accountParam, tagsParam string) error {
	return &core.PlatformDomainRuleException{
		GlobalisationMessageCode: "error.msg.accounting.rule." + accountParam + ".or." + tagsParam + ".required",
		DefaultUserMessage:       accountParam + " or " + tagsParam + " required",
		Args:                     []any{accountParam, tagsParam},
	}
}

func CodeValueNotFound(id int64) error {
	return &core.ResourceNotFoundException{
		GlobalisationMessageCode: "error.msg.codevalue.id.invalid",
		DefaultUserMessage:       fmt.Sprintf("Code value with identifier %d does not exist", id),
		Args:                     []any{id},
	}
}
