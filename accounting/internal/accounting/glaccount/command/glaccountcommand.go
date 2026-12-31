package command

import (
	"strings"

	"github.com/jbkolaka/fineract-go/accounting/pkg/accounting/common"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

var SupportedParameters = map[string]bool{
	"id": true, "name": true, "parentId": true, "glCode": true, "disabled": true,
	"manualEntriesAllowed": true, "type": true, "usage": true, "description": true, "tagId": true,
}

// GLAccountCommand mirrors org.apache.fineract.accounting.glaccount.command.GLAccountCommand.
type GLAccountCommand struct {
	ID                   *int64
	Name                 string
	ParentID             *int64
	GlCode               string
	Disabled             *bool
	ManualEntriesAllowed *bool
	Type                 *int
	Usage                *int
	Description          *string
	TagID                *int64
}

func FromJson(cmd *core.JsonCommand) (*GLAccountCommand, error) {
	if err := cmd.CheckForUnsupportedParameters(SupportedParameters); err != nil {
		return nil, err
	}
	c := &GLAccountCommand{
		ID:                   cmd.ExtractLong("id"),
		Name:                 cmd.ExtractString("name"),
		ParentID:             cmd.ExtractLong("parentId"),
		GlCode:               cmd.ExtractString("glCode"),
		Disabled:             cmd.ExtractBoolean("disabled"),
		ManualEntriesAllowed: cmd.ExtractBoolean("manualEntriesAllowed"),
		Type:                 cmd.ExtractIntegerSansLocale("type"),
		Usage:                cmd.ExtractIntegerSansLocale("usage"),
		TagID:                cmd.ExtractLong("tagId"),
	}
	if cmd.HasParameter("description") {
		s := cmd.ExtractString("description")
		c.Description = &s
	}
	return c, nil
}

func (c *GLAccountCommand) ValidateForCreate() error {
	v := core.NewDataValidatorBuilder(nil).Resource("GLAccount")
	v.Reset().Parameter("name").Value(c.Name).NotBlank().NotExceedingLengthOf(200)
	v.Reset().Parameter("glCode").Value(c.GlCode).NotBlank().NotExceedingLengthOf(45)
	v.Reset().Parameter("parentId").Value(c.ParentID).IgnoreIfNull().IntegerGreaterThanZero()
	v.Reset().Parameter("type").Value(c.Type).NotNull().InMinMaxRange(1, 5)
	v.Reset().Parameter("usage").Value(c.Usage).InMinMaxRange(1, 2)
	if c.Description != nil {
		v.Reset().Parameter("description").Value(*c.Description).NotExceedingLengthOf(500)
	}
	v.Reset().Parameter("manualEntriesAllowed").Value(c.ManualEntriesAllowed).NotBlank()
	v.Reset().Parameter("tagId").Value(c.TagID).IgnoreIfNull().LongGreaterThanZero()
	if v.HasError() {
		return &core.PlatformApiDataValidationException{Errors: v.DataValidationErrors}
	}
	return nil
}

func (c *GLAccountCommand) ValidateForUpdate() error {
	v := core.NewDataValidatorBuilder(nil).Resource("GLAccount")
	if c.Name != "" {
		v.Reset().Parameter("name").Value(c.Name).NotBlank().NotExceedingLengthOf(200)
	}
	if c.GlCode != "" {
		v.Reset().Parameter("glCode").Value(c.GlCode).NotBlank().NotExceedingLengthOf(45)
	}
	if c.ParentID != nil {
		v.Reset().Parameter("parentId").Value(c.ParentID).IntegerGreaterThanZero()
	}
	if c.Type != nil {
		v.Reset().Parameter("type").Value(c.Type).InMinMaxRange(1, 5)
	}
	if c.Usage != nil {
		v.Reset().Parameter("usage").Value(c.Usage).InMinMaxRange(1, 2)
	}
	if c.Description != nil {
		v.Reset().Parameter("description").Value(*c.Description).NotBlank().NotExceedingLengthOf(500)
	}
	if c.Disabled != nil {
		v.Reset().Parameter("disabled").Value(c.Disabled).IgnoreIfNull()
	}
	v.Reset().AnyOfNotNull(stringOrNil(c.Name), stringOrNil(c.GlCode), c.ParentID, c.Type, c.Description, c.Disabled)
	if c.TagID != nil {
		v.Reset().Parameter("tagId").Value(c.TagID).LongGreaterThanZero()
	}
	if v.HasError() {
		return &core.PlatformApiDataValidationException{Errors: v.DataValidationErrors}
	}
	return nil
}

func stringOrNil(s string) any {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return s
}

func (c *GLAccountCommand) IsHeaderAccount() bool {
	return c.Usage != nil && *c.Usage == int(common.GLAccountUsageHeader)
}
