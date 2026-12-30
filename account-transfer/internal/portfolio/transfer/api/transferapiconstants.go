package api

// general
const (
	LocaleParamName     = "locale"
	DateFormatParamName = "dateFormat"
)

// request parameters
const (
	IDParamName                                = "id"
	DestinationGroupIDParamName                = "destinationGroupId"
	Clients                                    = "clients"
	InheritDestinationGroupLoanOfficer         = "inheritDestinationGroupLoanOfficer"
	NewStaffIDParamName                        = "staffId"
	TransferActiveLoans                        = "transferActiveLoans"
	DestinationOfficeIDParamName               = "destinationOfficeId"
	Note                                       = "note"
	TransferDate                               = "transferDate"
	TransferClientLoanException                = "error.msg.cannot.transfer.client.as.loan.transaction.present.on.or.after.transfer.date"
	TransferClientLoanExceptionMessage         = "error msg cannot transfer client as loan transaction present on or after transfer date"
	TransferClientSavingsException             = "error.msg.cannot.transfer.client.as.savings.transaction.present.on.or.after.transfer.date"
	TransferClientSavingsExceptionMessage      = "error msg cannot transfer client as savings transaction present on or after transfer date"
	TransferClientToSameOfficeException        = "error.msg.cannot.transfer.client.as.selected.office.and.current.office.are.same"
	TransferClientToSameOfficeExceptionMessage = "error.msg.cannot.transfer.client.as.selected.office.and.current.office.are.same"
)
