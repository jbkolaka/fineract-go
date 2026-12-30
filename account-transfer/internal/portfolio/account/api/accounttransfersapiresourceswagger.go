package api

// --- Shared / Reusable DTO Types ---

type OfficeDetail struct {
	ID            int64  `json:"id,omitempty" example:"1"`
	Name          string `json:"name,omitempty" example:"HO"`
	NameDecorated string `json:"nameDecorated,omitempty" example:"HO"`
	ExternalID    string `json:"externalId,omitempty" example:"1"`
	OpeningDate   []int  `json:"openingDate,omitempty" example:"2009,1,1"`
	Hierarchy     string `json:"hierarchy,omitempty" example:"."`
}

type OfficeOption struct {
	ID            int64  `json:"id,omitempty" example:"1"`
	Name          string `json:"name,omitempty" example:"HO"`
	NameDecorated string `json:"nameDecorated,omitempty" example:"HO"`
}

type OfficeSummary struct {
	ID   int64  `json:"id,omitempty" example:"1"`
	Name string `json:"name,omitempty" example:"HO"`
}

type AccountTypeOption struct {
	ID          int64  `json:"id,omitempty" example:"2"`
	Code        string `json:"code,omitempty" example:"accountType.savings"`
	Description string `json:"description,omitempty" example:"Savings Account"`
}

type ClientOption struct {
	ID          int64  `json:"id,omitempty" example:"1"`
	DisplayName string `json:"displayName,omitempty" example:"Small shop"`
	OfficeID    int64  `json:"officeId,omitempty" example:"1"`
	OfficeName  string `json:"officeName,omitempty" example:"HO"`
}

type AccountSummary struct {
	ID        int64 `json:"id,omitempty" example:"1"`
	AccountNo int64 `json:"accountNo,omitempty" example:"000000001"`
}

type TransferCurrency struct {
	Code          string `json:"code,omitempty" example:"USD"`
	Name          string `json:"name,omitempty" example:"US Dollar"`
	DecimalPlaces int    `json:"decimalPlaces,omitempty" example:"2"`
	InMultiplesOf int    `json:"inMultiplesOf,omitempty" example:"0"`
	DisplaySymbol string `json:"displaySymbol,omitempty" example:"$"`
	NameCode      string `json:"nameCode,omitempty" example:"currency.USD"`
	DisplayLabel  string `json:"displayLabel,omitempty" example:"US Dollar ($)"`
}

// --- Template Response ---

type GetAccountTransfersTemplateResponse struct {
	TransferAmount         int64               `json:"transferAmount,omitempty" example:"0"`
	TransferDate           []int               `json:"transferDate,omitempty" example:"2013,8,15"`
	TransferTime           string              `json:"transferTime,omitempty" example:"09:00:00Z"`
	FromOffice             *OfficeDetail       `json:"fromOffice,omitempty"`
	FromAccountType        *AccountTypeOption  `json:"fromAccountType,omitempty"`
	FromOfficeOptions      []OfficeOption      `json:"fromOfficeOptions,omitempty"`
	FromClientOptions      []ClientOption      `json:"fromClientOptions,omitempty"`
	FromAccountTypeOptions []AccountTypeOption `json:"fromAccountTypeOptions,omitempty"`
	ToOfficeOptions        []OfficeOption      `json:"toOfficeOptions,omitempty"`
	ToAccountTypeOptions   []AccountTypeOption `json:"toAccountTypeOptions,omitempty"`
}

// --- Create Transfer Request & Response ---

type PostAccountTransfersRequest struct {
	FromOfficeID        int64   `json:"fromOfficeId,omitempty" example:"1"`
	FromClientID        int64   `json:"fromClientId,omitempty" example:"1"`
	FromAccountType     int     `json:"fromAccountType,omitempty" example:"2"`
	FromAccountID       int64   `json:"fromAccountId,omitempty" example:"1"`
	ToOfficeID          int64   `json:"toOfficeId,omitempty" example:"1"`
	ToClientID          int64   `json:"toClientId,omitempty" example:"1"`
	ToAccountType       int     `json:"toAccountType,omitempty" example:"2"`
	ToAccountID         int64   `json:"toAccountId,omitempty" example:"2"`
	DateFormat          string  `json:"dateFormat,omitempty" example:"dd MMMM yyyy"`
	Locale              string  `json:"locale,omitempty" example:"en"`
	TransferDate        string  `json:"transferDate,omitempty" example:"01 August 2011"`
	TransferTime        string  `json:"transferTime,omitempty" example:"14:30:00+05:30"`
	TransferAmount      float64 `json:"transferAmount,omitempty" example:"112.45"`
	TransferDescription string  `json:"transferDescription,omitempty" example:"A description of the transfer"`
	PaymentTypeID       int64   `json:"paymentTypeId,omitempty" example:"1"`
	AccountNumber       string  `json:"accountNumber,omitempty" example:"ACC-123"`
	CheckNumber         string  `json:"checkNumber,omitempty" example:"CHK-123"`
	RoutingCode         string  `json:"routingCode,omitempty" example:"RT-123"`
	ReceiptNumber       string  `json:"receiptNumber,omitempty" example:"RC-123"`
	BankNumber          string  `json:"bankNumber,omitempty" example:"BNK-123"`
}

type PostAccountTransfersResponse struct {
	SavingsID     int64 `json:"savingsId,omitempty" example:"1"`
	ResourceID    int64 `json:"resourceId,omitempty" example:"1"`
	SubResourceID int64 `json:"subResourceId,omitempty" example:"1"`
}

// --- List Transfers Response ---

type PaymentTypeSummary struct {
	ID   int64  `json:"id,omitempty" example:"1"`
	Name string `json:"name,omitempty" example:"Cash"`
}

type PaymentDetailData struct {
	ID            int64               `json:"id,omitempty" example:"1"`
	PaymentType   *PaymentTypeSummary `json:"paymentType,omitempty"`
	AccountNumber string              `json:"accountNumber,omitempty" example:"ACC-123"`
	CheckNumber   string              `json:"checkNumber,omitempty" example:"CHK-123"`
	RoutingCode   string              `json:"routingCode,omitempty" example:"RT-123"`
	ReceiptNumber string              `json:"receiptNumber,omitempty" example:"RC-123"`
	BankNumber    string              `json:"bankNumber,omitempty" example:"BNK-123"`
}

type GetAccountTransfersPageItem struct {
	ID                  int64              `json:"id,omitempty" example:"1"`
	Reversed            bool               `json:"reversed,omitempty" example:"false"`
	Currency            *TransferCurrency  `json:"currency,omitempty"`
	TransferAmount      float64            `json:"transferAmount,omitempty" example:"200"`
	TransferDate        []int              `json:"transferDate,omitempty" example:"2013,4,1"`
	TransferTime        string             `json:"transferTime,omitempty" example:"09:00:00Z"`
	TransferDescription string             `json:"transferDescription,omitempty" example:"pay off loan from savings."`
	FromOffice          *OfficeSummary     `json:"fromOffice,omitempty"`
	FromClient          *ClientOption      `json:"fromClient,omitempty"`
	FromAccountType     *AccountTypeOption `json:"fromAccountType,omitempty"`
	FromAccount         *AccountSummary    `json:"fromAccount,omitempty"`
	ToOffice            *OfficeSummary     `json:"toOffice,omitempty"`
	ToClient            *ClientOption      `json:"toClient,omitempty"`
	ToAccountType       *AccountTypeOption `json:"toAccountType,omitempty"`
	ToAccount           *AccountSummary    `json:"toAccount,omitempty"`
	PaymentDetailData   *PaymentDetailData `json:"paymentDetailData,omitempty"`
}

type GetAccountTransfersResponse struct {
	TotalFilteredRecords int                           `json:"totalFilteredRecords,omitempty" example:"4"`
	PageItems            []GetAccountTransfersPageItem `json:"pageItems,omitempty"`
}

// --- Refund by Transfer Template & Request/Response ---

type ClientStatus struct {
	ID          int64  `json:"id,omitempty" example:"300"`
	Code        string `json:"code,omitempty" example:"clientStatusType.active"`
	Description string `json:"description,omitempty" example:"Active"`
}

type ClientTimeline struct {
	SubmittedOnDate      []int  `json:"submittedOnDate,omitempty" example:"2012,2,1"`
	SubmittedByUsername  string `json:"submittedByUsername,omitempty" example:"mifos"`
	SubmittedByFirstname string `json:"submittedByFirstname,omitempty" example:"App"`
	SubmittedByLastname  string `json:"submittedByLastname,omitempty" example:"Administrator"`
	ActivatedOnDate      []int  `json:"activatedOnDate,omitempty" example:"2012,2,1"`
	ActivatedByUsername  string `json:"activatedByUsername,omitempty" example:"mifos"`
	ActivatedByFirstname string `json:"activatedByFirstname,omitempty" example:"App"`
	ActivatedByLastname  string `json:"activatedByLastname,omitempty" example:"Administrator"`
}

type RefundClientDetail struct {
	ID                   int64           `json:"id,omitempty" example:"1"`
	AccountNo            int64           `json:"accountNo,omitempty" example:"000000001"`
	Status               *ClientStatus   `json:"status,omitempty"`
	Active               bool            `json:"active,omitempty" example:"true"`
	ActivationDate       []int           `json:"activationDate,omitempty" example:"2012,2,1"`
	Firstname            string          `json:"firstname,omitempty" example:"Daniel"`
	Lastname             string          `json:"lastname,omitempty" example:"Owusu"`
	DisplayName          string          `json:"displayName,omitempty" example:"Daniel Owusu"`
	Gender               any             `json:"gender,omitempty"`
	ClientType           any             `json:"clientType,omitempty"`
	ClientClassification any             `json:"clientClassification,omitempty"`
	OfficeID             int64           `json:"officeId,omitempty" example:"1"`
	OfficeName           string          `json:"officeName,omitempty" example:"Head Office"`
	Timeline             *ClientTimeline `json:"timeline,omitempty"`
	Groups               any             `json:"groups,omitempty"`
}

type RefundAccountDetail struct {
	ID             int64             `json:"id,omitempty" example:"2"`
	AccountNo      int64             `json:"accountNo,omitempty" example:"000000002"`
	ClientID       int64             `json:"clientId,omitempty" example:"1"`
	ClientName     string            `json:"clientName,omitempty" example:"Daniel Owusu"`
	ProductID      int64             `json:"productId,omitempty" example:"1"`
	ProductName    string            `json:"productName,omitempty" example:"CTRL"`
	FieldOfficerID int64             `json:"fieldOfficerId,omitempty" example:"0"`
	Currency       *TransferCurrency `json:"currency,omitempty"`
}
