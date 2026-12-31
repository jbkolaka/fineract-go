package exception

import (
	"fmt"

	"github.com/jbkolaka/fineract-go/accounting/pkg/accounting/common"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

func NotFound(id int64) error {
	return &core.ResourceNotFoundException{
		GlobalisationMessageCode: "error.msg.financialActivityAccount.not.found",
		DefaultUserMessage:       fmt.Sprintf("Financial Activity account with Id %d does not exist", id),
		Args:                     []any{id},
	}
}

func Duplicate(activityID int) error {
	return &core.PlatformDomainRuleException{
		GlobalisationMessageCode: "error.msg.financialActivityAccount.exists",
		DefaultUserMessage:       fmt.Sprintf("Mapping for activity already exists %d", activityID),
		Args:                     []any{activityID},
	}
}

func Invalid(activity common.FinancialActivity, glAccountName, glCode string) error {
	return &core.PlatformDomainRuleException{
		GlobalisationMessageCode: "error.msg.financialActivityAccount.invalid",
		DefaultUserMessage: fmt.Sprintf("Financial Activity '%s' with Id :%d' can only be associated with a Ledger Account of Type %s"+
			" the provided Ledger Account '%s(%s)'  does not of the required type",
			activity.Code, activity.ID, activity.MappedGLAccountType.Code(), glAccountName, glCode),
		Args: []any{activity.Code, activity.ID, activity.MappedGLAccountType.Code(), glAccountName, glCode},
	}
}
