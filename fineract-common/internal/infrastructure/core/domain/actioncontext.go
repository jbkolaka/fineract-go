package coredomain

import businessdatedomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/businessdate/domain"

// ActionContext is the action context.
type ActionContext struct {
	order            int
	description      string
	businessDateType businessdatedomain.BusinessDateType
}

var (
	ActionContextDefault = ActionContext{
		order:            0,
		description:      "Default context",
		businessDateType: businessdatedomain.BusinessDateTypeBusinessDate,
	}
	ActionContextCOB = ActionContext{
		order:            1,
		description:      "Close of Business context",
		businessDateType: businessdatedomain.BusinessDateTypeCOBDate,
	}
)

var allActionContexts = []ActionContext{ActionContextDefault, ActionContextCOB}

func (a ActionContext) Order() int {
	return a.order
}

func (a ActionContext) Description() string {
	return a.description
}

func (a ActionContext) BusinessDateType() businessdatedomain.BusinessDateType {
	return a.businessDateType
}

func (a ActionContext) String() string {
	return a.Name()
}

func (a ActionContext) Name() string {
	switch a {
	case ActionContextDefault:
		return "DEFAULT"
	case ActionContextCOB:
		return "COB"
	default:
		return ""
	}
}
