package exception

import (
	"fmt"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

func NotFound(id int64) error {
	return &core.ResourceNotFoundException{
		GlobalisationMessageCode: "error.msg.glclosure.id.invalid",
		DefaultUserMessage:       fmt.Sprintf("Accounting Closure with identifier %d does not exist", id),
		Args:                     []any{id},
	}
}

func Duplicate(officeID int64, closureDate time.Time) error {
	date := closureDate.Format("2006-01-02")
	return &core.PlatformDomainRuleException{
		GlobalisationMessageCode: "error.msg.glclosure.glcode.duplicate",
		DefaultUserMessage:       fmt.Sprintf("An accounting closure for branch with Id %d already exists for the date %s", officeID, date),
		Args:                     []any{officeID, date},
	}
}

func FutureDate(date time.Time) error {
	return &core.PlatformDomainRuleException{
		GlobalisationMessageCode: "error.msg.glclosure.invalid.future.date",
		DefaultUserMessage:       "Accounting closures cannot be made for a future date",
		Args:                     []any{date.Format("2006-01-02")},
	}
}

func AccountingClosed(date time.Time) error {
	return &core.PlatformDomainRuleException{
		GlobalisationMessageCode: "error.msg.glclosure.invalid.accounting.closed",
		DefaultUserMessage:       "Accounting Closure for this branch has already been defined for a greater date",
		Args:                     []any{date.Format("2006-01-02")},
	}
}

func InvalidDelete(officeID int64, officeName string, latestDate time.Time) error {
	return &core.PlatformDomainRuleException{
		GlobalisationMessageCode: "error.msg.glclosure.invalid.delete",
		DefaultUserMessage: fmt.Sprintf("The latest closure for office with Id %d and name %s is on %s, cannot delete closure before that date",
			officeID, officeName, latestDate.Format("2006-01-02")),
		Args: []any{officeID, officeName, latestDate.Format("2006-01-02")},
	}
}
