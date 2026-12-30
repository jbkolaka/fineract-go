package service

import (
	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
)

// PortfolioCommandSourceWritePlatformService records portfolio commands.
type PortfolioCommandSourceWritePlatformService interface {
	LogCommandSource(commandRequest *CommandWrapper) (*coredata.CommandProcessingResult, error)
}

// CommandWrapper describes a write command.
type CommandWrapper struct {
	EntityName string
	ActionName string
	EntityID   int64
	JSON       string
}

// CommandWrapperBuilder builds CommandWrapper values.
type CommandWrapperBuilder struct {
	wrapper *CommandWrapper
}

func NewCommandWrapperBuilder() *CommandWrapperBuilder {
	return &CommandWrapperBuilder{wrapper: &CommandWrapper{}}
}

func (b *CommandWrapperBuilder) CreateAccountNumberFormat() *CommandWrapperBuilder {
	b.wrapper.EntityName = "ACCOUNTNUMBERFORMAT"
	b.wrapper.ActionName = "CREATE"
	return b
}

func (b *CommandWrapperBuilder) UpdateAccountNumberFormat(id int64) *CommandWrapperBuilder {
	b.wrapper.EntityName = "ACCOUNTNUMBERFORMAT"
	b.wrapper.ActionName = "UPDATE"
	b.wrapper.EntityID = id
	return b
}

func (b *CommandWrapperBuilder) DeleteAccountNumberFormat(id int64) *CommandWrapperBuilder {
	b.wrapper.EntityName = "ACCOUNTNUMBERFORMAT"
	b.wrapper.ActionName = "DELETE"
	b.wrapper.EntityID = id
	return b
}

func (b *CommandWrapperBuilder) WithJSON(json string) *CommandWrapperBuilder {
	b.wrapper.JSON = json
	return b
}

func (b *CommandWrapperBuilder) Build() *CommandWrapper {
	return b.wrapper
}
