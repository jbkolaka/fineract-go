package data

import coredomain "github.com/jbkolaka/fineract-go/fineract-common/internal/infrastructure/core/domain"

// CommandProcessingResultBuilder builds a CommandProcessingResult.
type CommandProcessingResultBuilder struct {
	commandID              *int64
	officeID               *int64
	groupID                *int64
	clientID               *int64
	loanID                 *int64
	savingsID              *int64
	resourceIdentifier     *string
	entityID               *int64
	subEntityID            *int64
	gsimID                 *int64
	glimID                 *int64
	transactionID          *string
	changes                map[string]interface{}
	creditBureauReportData map[string]interface{}
	productID              *int64
	rollbackTransaction    bool
	entityExternalID       *coredomain.ExternalID
	subEntityExternalID    *coredomain.ExternalID
	loanExternalID         *coredomain.ExternalID
	subResources           []CommandProcessingSubResourceResult
}

func NewCommandProcessingResultBuilder() *CommandProcessingResultBuilder {
	return &CommandProcessingResultBuilder{
		entityExternalID:    coredomain.EmptyExternalID(),
		subEntityExternalID: coredomain.EmptyExternalID(),
		loanExternalID:      coredomain.EmptyExternalID(),
	}
}

func (b *CommandProcessingResultBuilder) Build() *CommandProcessingResult {
	return CommandProcessingResultFromDetails(b.commandID, b.officeID, b.groupID, b.clientID, b.loanID, b.savingsID,
		b.resourceIdentifier, b.entityID, b.gsimID, b.glimID, b.creditBureauReportData, b.transactionID, b.changes,
		b.productID, &b.rollbackTransaction, b.subEntityID, b.entityExternalID, b.subEntityExternalID, b.loanExternalID,
		b.subResources)
}

func (b *CommandProcessingResultBuilder) WithCommandID(withCommandID *int64) *CommandProcessingResultBuilder {
	b.commandID = withCommandID
	return b
}

func (b *CommandProcessingResultBuilder) With(withChanges map[string]interface{}) *CommandProcessingResultBuilder {
	b.changes = withChanges
	return b
}

func (b *CommandProcessingResultBuilder) WithResourceIDAsString(withResourceIdentifier string) *CommandProcessingResultBuilder {
	b.resourceIdentifier = &withResourceIdentifier
	return b
}

func (b *CommandProcessingResultBuilder) WithEntityID(withEntityID *int64) *CommandProcessingResultBuilder {
	b.entityID = withEntityID
	return b
}

func (b *CommandProcessingResultBuilder) WithSubEntityID(withSubEntityID *int64) *CommandProcessingResultBuilder {
	b.subEntityID = withSubEntityID
	return b
}

func (b *CommandProcessingResultBuilder) WithOfficeID(withOfficeID *int64) *CommandProcessingResultBuilder {
	b.officeID = withOfficeID
	return b
}

func (b *CommandProcessingResultBuilder) WithClientID(withClientID *int64) *CommandProcessingResultBuilder {
	b.clientID = withClientID
	return b
}

func (b *CommandProcessingResultBuilder) WithGroupID(withGroupID *int64) *CommandProcessingResultBuilder {
	b.groupID = withGroupID
	return b
}

func (b *CommandProcessingResultBuilder) WithLoanID(withLoanID *int64) *CommandProcessingResultBuilder {
	b.loanID = withLoanID
	return b
}

func (b *CommandProcessingResultBuilder) WithSavingsID(withSavingsID *int64) *CommandProcessingResultBuilder {
	b.savingsID = withSavingsID
	return b
}

func (b *CommandProcessingResultBuilder) WithTransactionID(withTransactionID string) *CommandProcessingResultBuilder {
	b.transactionID = &withTransactionID
	return b
}

func (b *CommandProcessingResultBuilder) WithProductID(productID *int64) *CommandProcessingResultBuilder {
	b.productID = productID
	return b
}

func (b *CommandProcessingResultBuilder) WithGsimID(gsimID *int64) *CommandProcessingResultBuilder {
	b.gsimID = gsimID
	return b
}

func (b *CommandProcessingResultBuilder) WithGlimID(glimID *int64) *CommandProcessingResultBuilder {
	b.glimID = glimID
	return b
}

func (b *CommandProcessingResultBuilder) WithCreditReport(withCreditReport map[string]interface{}) *CommandProcessingResultBuilder {
	b.creditBureauReportData = withCreditReport
	return b
}

func (b *CommandProcessingResultBuilder) SetRollbackTransaction(rollbackTransaction bool) *CommandProcessingResultBuilder {
	b.rollbackTransaction = b.rollbackTransaction || rollbackTransaction
	return b
}

func (b *CommandProcessingResultBuilder) WithEntityExternalID(entityExternalID *coredomain.ExternalID) *CommandProcessingResultBuilder {
	b.entityExternalID = entityExternalID
	return b
}

func (b *CommandProcessingResultBuilder) WithSubEntityExternalID(subEntityExternalID *coredomain.ExternalID) *CommandProcessingResultBuilder {
	b.subEntityExternalID = subEntityExternalID
	return b
}

func (b *CommandProcessingResultBuilder) WithLoanExternalID(loanExternalID *coredomain.ExternalID) *CommandProcessingResultBuilder {
	b.loanExternalID = loanExternalID
	return b
}

func (b *CommandProcessingResultBuilder) WithSubResources(subResources []CommandProcessingSubResourceResult) *CommandProcessingResultBuilder {
	b.subResources = subResources
	return b
}
