package dataqueriesapi

const (
	CategoryPPI     = 200
	CategoryDefault = 100

	CategoryParamName    = "category"
	LocalParamName       = "locale"
	DatatableResourceName = "dataTables"

	CreatedAtFieldName = "created_at"
	UpdatedAtFieldName = "updated_at"

	// associationParameters
	AllAssociateParamName                   = "all"
	RepaymentScheduleAssociateParamName     = "repaymentSchedule"
	SummaryAssociateParamName               = "summary"
	OriginalScheduleAssociateParamName      = "originalSchedule"
	TransactionsAssociateParamName          = "transactions"
	ChargesAssociateParamName               = "charges"
	GuarantorsAssociateParamName            = "guarantors"
	CollateralAssociateParamName            = "collateral"
	NotesAssociateParamName                 = "notes"
	LinkedAccountAssociateParamName         = "linkedAccount"
	MultiDisburseDetailsAssociateParamName  = "multiDisburseDetails"
	FutureScheduleAssociateParamName        = "futureSchedule"
	LoanTermVariationsAssociateParamName    = "loanTermVariations"
	MeetingAssociateParamName               = "meeting"
	EMIAmountVariationsAssociateParamName   = "emiAmountVariations"
	CollectionAssociateParamName            = "collection"
	OriginatorsAssociateParamName           = "originators"

	TableColumnCodeMappings = "x_table_column_code_mappings"
	TableRegisteredTable    = "x_registered_table"
	TableFieldID            = "id"

	APIParamColumns           = "columns"
	APIParamChangeColumns     = "changeColumns"
	APIParamAddColumns        = "addColumns"
	APIParamDropColumns       = "dropColumns"
	APIParamDatatableName     = "datatableName"
	APIParamAppTableName      = "apptableName"
	APIParamSubType           = "entitySubType"
	APIParamMultiRow          = "multiRow"

	APIFieldName     = "name"
	APIFieldNewName  = "newName"
	APIFieldType     = "type"
	APIFieldLength   = "length"
	APIFieldMandatory = "mandatory"
	APIFieldUnique   = "unique"
	APIFieldIndexed  = "indexed"
	APIFieldAfter    = "after"
	APIFieldCode     = "code"
	APIFieldNewCode  = "newCode"

	APIFieldTypeString   = "string"
	APIFieldTypeNumber   = "number"
	APIFieldTypeBoolean  = "boolean"
	APIFieldTypeDecimal  = "decimal"
	APIFieldTypeDate     = "date"
	APIFieldTypeDateTime = "datetime"
	APIFieldTypeTimestamp = "timestamp"
	APIFieldTypeText     = "text"
	APIFieldTypeJSON     = "json"
	APIFieldTypeDropdown = "dropdown"
)
