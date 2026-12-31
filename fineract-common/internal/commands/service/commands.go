package service

import (
	coredata "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/data"
)

// Attributes stored in the request context for idempotent command processing.
const (
	IDEMPOTENCYKeyAttribute = "idempotencyKey"
	IDEMPOTENCYKeyStoreFlag  = "idempotencyKeyStoreFlag"
	CommandSourceID          = "commandSourceId"
)

// CommandSourceService persists the result of a processed command.
type CommandSourceService interface {
	SaveResult(commandID int64, response int, body *string) error
}

// CommandSource holds the outcome of a processed command.
type CommandSource struct {
	result         string
	resultStatus   *int
}

func (c *CommandSource) Result() string {
	if c == nil {
		return ""
	}
	return c.result
}

func (c *CommandSource) ResultStatusCode() *int {
	if c == nil {
		return nil
	}
	return c.resultStatus
}

// PortfolioCommandSourceWritePlatformService records portfolio commands.
type PortfolioCommandSourceWritePlatformService interface {
	LogCommandSource(commandRequest *CommandWrapper) (*coredata.CommandProcessingResult, error)
}

// CommandWrapper describes a write command.
type CommandWrapper struct {
	EntityName          string
	ActionName          string
	EntityID            int64
	SubEntityID         int64
	ExternalServiceName string
	JSON                string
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

func (b *CommandWrapperBuilder) CreateCode() *CommandWrapperBuilder {
	b.wrapper.EntityName = "CODE"
	b.wrapper.ActionName = "CREATE"
	return b
}

func (b *CommandWrapperBuilder) UpdateCode(id int64) *CommandWrapperBuilder {
	b.wrapper.EntityName = "CODE"
	b.wrapper.ActionName = "UPDATE"
	b.wrapper.EntityID = id
	return b
}

func (b *CommandWrapperBuilder) DeleteCode(id int64) *CommandWrapperBuilder {
	b.wrapper.EntityName = "CODE"
	b.wrapper.ActionName = "DELETE"
	b.wrapper.EntityID = id
	return b
}

func (b *CommandWrapperBuilder) CreateCodeValue(codeID int64) *CommandWrapperBuilder {
	b.wrapper.EntityName = "CODEVALUE"
	b.wrapper.ActionName = "CREATE"
	b.wrapper.EntityID = codeID
	return b
}

func (b *CommandWrapperBuilder) UpdateCodeValueByID(codeID, codeValueID int64) *CommandWrapperBuilder {
	b.wrapper.EntityName = "CODEVALUE"
	b.wrapper.ActionName = "UPDATE"
	b.wrapper.EntityID = codeID
	b.wrapper.SubEntityID = codeValueID
	return b
}

func (b *CommandWrapperBuilder) DeleteCodeValueByID(codeID, codeValueID int64) *CommandWrapperBuilder {
	b.wrapper.EntityName = "CODEVALUE"
	b.wrapper.ActionName = "DELETE"
	b.wrapper.EntityID = codeID
	b.wrapper.SubEntityID = codeValueID
	return b
}

func (b *CommandWrapperBuilder) CreateCodeValueByCodeName(codeID int64, codeName string) *CommandWrapperBuilder {
	b.wrapper.EntityName = "CODEVALUE"
	b.wrapper.ActionName = "CREATE"
	b.wrapper.EntityID = codeID
	return b
}

func (b *CommandWrapperBuilder) UpdateCodeValueByCodeName(codeName string, codeID, codeValueID int64) *CommandWrapperBuilder {
	b.wrapper.EntityName = "CODEVALUE"
	b.wrapper.ActionName = "UPDATE"
	b.wrapper.EntityID = codeID
	b.wrapper.SubEntityID = codeValueID
	return b
}

func (b *CommandWrapperBuilder) DeleteCodeValueByCodeName(codeName string, codeID, codeValueID int64) *CommandWrapperBuilder {
	b.wrapper.EntityName = "CODEVALUE"
	b.wrapper.ActionName = "DELETE"
	b.wrapper.EntityID = codeID
	b.wrapper.SubEntityID = codeValueID
	return b
}

func (b *CommandWrapperBuilder) UpdateExternalServiceProperties(serviceName string) *CommandWrapperBuilder {
	b.wrapper.EntityName = "EXTERNALSERVICE"
	b.wrapper.ActionName = "UPDATE"
	b.wrapper.ExternalServiceName = serviceName
	return b
}

func (b *CommandWrapperBuilder) UpdateGlobalConfiguration(id int64) *CommandWrapperBuilder {
	b.wrapper.EntityName = "GLOBALCONFIGURATION"
	b.wrapper.ActionName = "UPDATE"
	b.wrapper.EntityID = id
	return b
}
