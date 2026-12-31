// Package api holds the constants of org.apache.fineract.portfolio.client.api.ClientApiConstants
// and org.apache.fineract.portfolio.client.data.ClientApiCollectionConstants.
package api

const (
	ClientResourceName              = "client"
	ClientChargesResourceName       = "CLIENTCHARGE"
	ClientClosureReason             = "ClientClosureReason"
	ClientRejectReason              = "ClientRejectReason"
	ClientWithdrawReason            = "ClientWithdrawReason"
	Gender                          = "Gender"
	ClientType                      = "ClientType"
	ClientClassification            = "ClientClassification"
	ClientNonPersonConstitution     = "Constitution"
	ClientNonPersonMainBusinessLine = "Main Business Line"

	LocaleParamName                 = "locale"
	DateFormatParamName             = "dateFormat"
	AddressParamName                = "address"
	FamilyMembersParamName          = "familyMembers"
	IDParamName                     = "id"
	GroupIDParamName                = "groupId"
	AccountNoParamName              = "accountNo"
	ExternalIDParamName             = "externalId"
	MobileNoParamName               = "mobileNo"
	EmailAddressParamName           = "emailAddress"
	FirstnameParamName              = "firstname"
	MiddlenameParamName             = "middlename"
	LastnameParamName               = "lastname"
	FullnameParamName               = "fullname"
	DisplaynameParamName            = "displayname"
	OfficeIDParamName               = "officeId"
	ActiveParamName                 = "active"
	ActivationDateParamName         = "activationDate"
	ReactivationDateParamName       = "reactivationDate"
	StaffIDParamName                = "staffId"
	IsStaffParamName                = "isStaff"
	ClosureDateParamName            = "closureDate"
	ClosureReasonIDParamName        = "closureReasonId"
	ReopenedDateParamName           = "reopenedDate"
	RejectionDateParamName          = "rejectionDate"
	RejectionReasonIDParamName      = "rejectionReasonId"
	WithdrawalDateParamName         = "withdrawalDate"
	WithdrawalReasonIDParamName     = "withdrawalReasonId"
	SubmittedOnDateParamName        = "submittedOnDate"
	SavingsProductIDParamName       = "savingsProductId"
	SavingsAccountIDParamName       = "savingsAccountId"
	DateOfBirthParamName            = "dateOfBirth"
	GenderIDParamName               = "genderId"
	ClientTypeIDParamName           = "clientTypeId"
	ClientClassificationIDParamName = "clientClassificationId"
	LegalFormIDParamName            = "legalFormId"
	ClientNonPersonDetailsParamName = "clientNonPersonDetails"
	IncorpNumberParamName           = "incorpNumber"
	RemarksParamName                = "remarks"
	IncorpValidityTillParamName     = "incorpValidityTillDate"
	ConstitutionIDParamName         = "constitutionId"
	MainBusinessLineIDParamName     = "mainBusinessLineId"
	StatusParamName                 = "status"
	DatatablesParamName             = "datatables"
)

func StringSet(items ...string) map[string]bool {
	m := make(map[string]bool, len(items))
	for _, it := range items {
		m[it] = true
	}
	return m
}

// ClientCreateRequestDataParameters mirrors CLIENT_CREATE_REQUEST_DATA_PARAMETERS.
var ClientCreateRequestDataParameters = StringSet(FamilyMembersParamName, AddressParamName,
	LocaleParamName, DateFormatParamName, GroupIDParamName, AccountNoParamName, ExternalIDParamName,
	MobileNoParamName, EmailAddressParamName, FirstnameParamName, MiddlenameParamName, LastnameParamName,
	FullnameParamName, OfficeIDParamName, ActiveParamName, ActivationDateParamName, StaffIDParamName,
	SubmittedOnDateParamName, SavingsProductIDParamName, DateOfBirthParamName, GenderIDParamName,
	ClientTypeIDParamName, ClientClassificationIDParamName, ClientNonPersonDetailsParamName,
	DisplaynameParamName, LegalFormIDParamName, DatatablesParamName, IsStaffParamName)

// ClientNonPersonCreateRequestDataParameters mirrors CLIENT_NON_PERSON_CREATE_REQUEST_DATA_PARAMETERS.
var ClientNonPersonCreateRequestDataParameters = StringSet(FamilyMembersParamName, AddressParamName,
	LocaleParamName, DateFormatParamName, IncorpNumberParamName, RemarksParamName,
	IncorpValidityTillParamName, ConstitutionIDParamName, MainBusinessLineIDParamName, DatatablesParamName)

// ClientUpdateRequestDataParameters mirrors CLIENT_UPDATE_REQUEST_DATA_PARAMETERS.
var ClientUpdateRequestDataParameters = StringSet(LocaleParamName, DateFormatParamName,
	AccountNoParamName, ExternalIDParamName, MobileNoParamName, EmailAddressParamName, FirstnameParamName,
	MiddlenameParamName, LastnameParamName, FullnameParamName, ActiveParamName, ActivationDateParamName,
	StaffIDParamName, SavingsProductIDParamName, DateOfBirthParamName, GenderIDParamName,
	ClientTypeIDParamName, ClientClassificationIDParamName, SubmittedOnDateParamName,
	ClientNonPersonDetailsParamName, DisplaynameParamName, LegalFormIDParamName, IsStaffParamName)

// ClientNonPersonUpdateRequestDataParameters mirrors CLIENT_NON_PERSON_UPDATE_REQUEST_DATA_PARAMETERS.
var ClientNonPersonUpdateRequestDataParameters = StringSet(LocaleParamName, DateFormatParamName,
	IncorpNumberParamName, RemarksParamName, IncorpValidityTillParamName, ConstitutionIDParamName,
	MainBusinessLineIDParamName)

var ActivationRequestDataParameters = StringSet(LocaleParamName, DateFormatParamName, ActivationDateParamName)

var ReactivationRequestDataParameters = StringSet(LocaleParamName, DateFormatParamName, ReactivationDateParamName)

var ClientCloseRequestDataParameters = StringSet(LocaleParamName, DateFormatParamName,
	ClosureDateParamName, ClosureReasonIDParamName)

var ClientRejectDataParameters = StringSet(LocaleParamName, DateFormatParamName,
	RejectionDateParamName, RejectionReasonIDParamName)

var ClientWithdrawDataParameters = StringSet(LocaleParamName, DateFormatParamName,
	WithdrawalDateParamName, WithdrawalReasonIDParamName)

var UndoRejectionRequestDataParameters = StringSet(LocaleParamName, DateFormatParamName, ReopenedDateParamName)

var UndoWithdrawnRequestDataParameters = StringSet(LocaleParamName, DateFormatParamName, ReopenedDateParamName)

var AssignStaffRequestDataParameters = StringSet(StaffIDParamName)
