package api

// --- Shared / Reusable Standing Instruction DTOs ---

type StandingInstructionOfficeDetail struct {
	ID            int64  `json:"id,omitempty" example:"1"`
	Name          string `json:"name,omitempty" example:"Head Office"`
	DecoratedName string `json:"decoratedName,omitempty" example:"Head Office"`
	ExternalID    string `json:"externalId,omitempty" example:"1"`
	OpeningDate   []int  `json:"openingDate,omitempty" example:"2009,1,1"`
	Hierarchy     string `json:"hierarchy,omitempty" example:"."`
}

type StandingInstructionOfficeOption struct {
	ID            int64  `json:"id,omitempty" example:"1"`
	Name          string `json:"name,omitempty" example:"Head Office"`
	NameDecorated string `json:"nameDecorated,omitempty" example:"Head Office"`
}

type StandingInstructionOfficeSummary struct {
	ID   int64  `json:"id,omitempty" example:"1"`
	Name string `json:"name,omitempty" example:"Head Office"`
}

type StandingInstructionClientSummary struct {
	ID          int64  `json:"id,omitempty" example:"1"`
	DisplayName string `json:"displayName,omitempty" example:"Test test"`
	OfficeID    int64  `json:"officeId,omitempty" example:"1"`
	OfficeName  string `json:"officeName,omitempty" example:"Head Office"`
}

type StandingInstructionAccountSummary struct {
	ID          int64  `json:"id,omitempty" example:"14"`
	AccountNo   int64  `json:"accountNo,omitempty" example:"000000014"`
	ProductID   int64  `json:"productId,omitempty" example:"1"`
	ProductName string `json:"productName,omitempty" example:"savings old"`
}

// StandingInstructionEnumOption represents Fineract enum/option objects (accountType, transferType, status, priority, recurrenceType, recurrenceFrequency).
type StandingInstructionEnumOption struct {
	ID    int    `json:"id,omitempty" example:"1"`
	Code  string `json:"code,omitempty" example:"accountTransferType.account.transfer"`
	Value string `json:"value,omitempty" example:"Account Transfer"`
}

// --- Template Response ---

type GetStandingInstructionsTemplateResponse struct {
	FromOffice                 *StandingInstructionOfficeDetail   `json:"fromOffice,omitempty"`
	FromAccountType            *StandingInstructionEnumOption     `json:"fromAccountType,omitempty"`
	FromOfficeOptions          []StandingInstructionOfficeOption  `json:"fromOfficeOptions,omitempty"`
	FromClientOptions          []StandingInstructionClientSummary `json:"fromClientOptions,omitempty"`
	FromAccountTypeOptions     []StandingInstructionEnumOption    `json:"fromAccountTypeOptions,omitempty"`
	ToOfficeOptions            []StandingInstructionOfficeOption  `json:"toOfficeOptions,omitempty"`
	ToAccountTypeOptions       []StandingInstructionEnumOption    `json:"toAccountTypeOptions,omitempty"`
	TransferTypeOptions        []StandingInstructionEnumOption    `json:"transferTypeOptions,omitempty"`
	StatusOptions              []StandingInstructionEnumOption    `json:"statusOptions,omitempty"`
	InstructionTypeOptions     []StandingInstructionEnumOption    `json:"instructionTypeOptions,omitempty"`
	PriorityOptions            []StandingInstructionEnumOption    `json:"priorityOptions,omitempty"`
	RecurrenceTypeOptions      []StandingInstructionEnumOption    `json:"recurrenceTypeOptions,omitempty"`
	RecurrenceFrequencyOptions []StandingInstructionEnumOption    `json:"recurrenceFrequencyOptions,omitempty"`
}

// --- List & Single Standing Instruction Responses ---

type GetStandingInstructionsPageItem struct {
	ID                   int64                              `json:"id,omitempty" example:"1"`
	AccountDetailID      int64                              `json:"accountDetailId,omitempty" example:"6"`
	Name                 string                             `json:"name,omitempty" example:"test standing"`
	FromOffice           *StandingInstructionOfficeSummary  `json:"fromOffice,omitempty"`
	FromClient           *StandingInstructionClientSummary  `json:"fromClient,omitempty"`
	FromAccountType      *StandingInstructionEnumOption     `json:"fromAccountType,omitempty"`
	FromAccount          *StandingInstructionAccountSummary `json:"fromAccount,omitempty"`
	ToOffice             *StandingInstructionOfficeSummary  `json:"toOffice,omitempty"`
	ToClient             *StandingInstructionClientSummary  `json:"toClient,omitempty"`
	ToAccountType        *StandingInstructionEnumOption     `json:"toAccountType,omitempty"`
	ToAccount            *StandingInstructionAccountSummary `json:"toAccount,omitempty"`
	TransferType         *StandingInstructionEnumOption     `json:"transferType,omitempty"`
	Priority             *StandingInstructionEnumOption     `json:"priority,omitempty"`
	InstructionType      *StandingInstructionEnumOption     `json:"instructionType,omitempty"`
	Status               *StandingInstructionEnumOption     `json:"status,omitempty"`
	Amount               float64                            `json:"amount,omitempty" example:"150.000000"`
	ValidFrom            []int                              `json:"validFrom,omitempty" example:"2014,4,3"`
	RecurrenceType       *StandingInstructionEnumOption     `json:"recurrenceType,omitempty"`
	RecurrenceFrequency  *StandingInstructionEnumOption     `json:"recurrenceFrequency,omitempty"`
	RecurrenceInterval   int                                `json:"recurrenceInterval,omitempty" example:"1"`
	RecurrenceOnMonthDay []int                              `json:"recurrenceOnMonthDay,omitempty" example:"4,3"`
	AllowPartialTransfer bool                               `json:"allowPartialTransfer,omitempty" example:"false"`
}

type GetStandingInstructionsResponse struct {
	TotalFilteredRecords int                               `json:"totalFilteredRecords,omitempty" example:"2"`
	PageItems            []GetStandingInstructionsPageItem `json:"pageItems,omitempty"`
}

type GetStandingInstructionsStandingInstructionIDResponse struct {
	ID                   int64                              `json:"id,omitempty" example:"1"`
	AccountDetailID      int64                              `json:"accountDetailId,omitempty" example:"6"`
	Name                 string                             `json:"name,omitempty" example:"test standing"`
	FromOffice           *StandingInstructionOfficeSummary  `json:"fromOffice,omitempty"`
	FromClient           *StandingInstructionClientSummary  `json:"fromClient,omitempty"`
	FromAccountType      *StandingInstructionEnumOption     `json:"fromAccountType,omitempty"`
	FromAccount          *StandingInstructionAccountSummary `json:"fromAccount,omitempty"`
	ToOffice             *StandingInstructionOfficeSummary  `json:"toOffice,omitempty"`
	ToClient             *StandingInstructionClientSummary  `json:"toClient,omitempty"`
	ToAccountType        *StandingInstructionEnumOption     `json:"toAccountType,omitempty"`
	ToAccount            *StandingInstructionAccountSummary `json:"toAccount,omitempty"`
	TransferType         *StandingInstructionEnumOption     `json:"transferType,omitempty"`
	Priority             *StandingInstructionEnumOption     `json:"priority,omitempty"`
	InstructionType      *StandingInstructionEnumOption     `json:"instructionType,omitempty"`
	Status               *StandingInstructionEnumOption     `json:"status,omitempty"`
	Amount               float64                            `json:"amount,omitempty" example:"150.000000"`
	ValidFrom            []int                              `json:"validFrom,omitempty" example:"2014,4,3"`
	RecurrenceType       *StandingInstructionEnumOption     `json:"recurrenceType,omitempty"`
	RecurrenceFrequency  *StandingInstructionEnumOption     `json:"recurrenceFrequency,omitempty"`
	RecurrenceInterval   int                                `json:"recurrenceInterval,omitempty" example:"1"`
	RecurrenceOnMonthDay []int                              `json:"recurrenceOnMonthDay,omitempty" example:"4,3"`
	LastRunDate          []int                              `json:"lastRunDate,omitempty" example:"2014,5,3"`
}
