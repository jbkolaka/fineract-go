// Package data holds the translation of
// org.apache.fineract.portfolio.client.data.ClientData and its helper data objects.
package data

import (
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/core"

	officedata "github.com/jbkolaka/fineract-go/client-organisation/internal/organisation/office/data"
	clientdomain "github.com/jbkolaka/fineract-go/client-organisation/internal/portfolio/client/domain"
)

// CodeValueData mirrors org.apache.fineract.infrastructure.codes.data.CodeValueData.
type CodeValueData struct {
	ID          *int64 `json:"id,omitempty"`
	Name        string `json:"name,omitempty"`
	Position    *int   `json:"position,omitempty"`
	Description string `json:"description,omitempty"`
	Active      *bool  `json:"active,omitempty"`
	Mandatory   *bool  `json:"mandatory,omitempty"`
}

func CodeValueDataInstance(id int64, name string) *CodeValueData {
	return &CodeValueData{ID: &id, Name: name}
}

// ClientTimelineData mirrors org.apache.fineract.portfolio.client.data.ClientTimelineData.
type ClientTimelineData struct {
	SubmittedOnDate      *time.Time `json:"submittedOnDate,omitempty"`
	SubmittedByUsername  string     `json:"submittedByUsername,omitempty"`
	SubmittedByFirstname string     `json:"submittedByFirstname,omitempty"`
	SubmittedByLastname  string     `json:"submittedByLastname,omitempty"`

	ActivatedOnDate      *time.Time `json:"activatedOnDate,omitempty"`
	ActivatedByUsername  string     `json:"activatedByUsername,omitempty"`
	ActivatedByFirstname string     `json:"activatedByFirstname,omitempty"`
	ActivatedByLastname  string     `json:"activatedByLastname,omitempty"`

	ClosedOnDate      *time.Time `json:"closedOnDate,omitempty"`
	ClosedByUsername  string     `json:"closedByUsername,omitempty"`
	ClosedByFirstname string     `json:"closedByFirstname,omitempty"`
	ClosedByLastname  string     `json:"closedByLastname,omitempty"`
}

// ClientNonPersonData mirrors org.apache.fineract.portfolio.client.data.ClientNonPersonData.
type ClientNonPersonData struct {
	Constitution           *CodeValueData `json:"constitution,omitempty"`
	IncorpNumber           string         `json:"incorpNumber,omitempty"`
	IncorpValidityTillDate *time.Time     `json:"incorpValidityTillDate,omitempty"`
	MainBusinessLine       *CodeValueData `json:"mainBusinessLine,omitempty"`
	Remarks                string         `json:"remarks,omitempty"`

	MainBusinessLineID *int64 `json:"mainBusinessLineId,omitempty"`
	ConstitutionID     *int64 `json:"constitutionId,omitempty"`
	Locale             string `json:"locale,omitempty"`
	DateFormat         string `json:"dateFormat,omitempty"`
}

// ClientData mirrors org.apache.fineract.portfolio.client.data.ClientData.
type ClientData struct {
	ID             *int64               `json:"id,omitempty"`
	AccountNo      string               `json:"accountNo,omitempty"`
	ExternalID     string               `json:"externalId,omitempty"`
	Status         *core.EnumOptionData `json:"status,omitempty"`
	SubStatus      *CodeValueData       `json:"subStatus,omitempty"`
	Active         *bool                `json:"active,omitempty"`
	ActivationDate *time.Time           `json:"activationDate,omitempty"`

	Firstname            string         `json:"firstname,omitempty"`
	Middlename           string         `json:"middlename,omitempty"`
	Lastname             string         `json:"lastname,omitempty"`
	Fullname             string         `json:"fullname,omitempty"`
	DisplayName          string         `json:"displayName,omitempty"`
	MobileNo             string         `json:"mobileNo,omitempty"`
	EmailAddress         string         `json:"emailAddress,omitempty"`
	DateOfBirth          *time.Time     `json:"dateOfBirth,omitempty"`
	Gender               *CodeValueData `json:"gender,omitempty"`
	ClientType           *CodeValueData `json:"clientType,omitempty"`
	ClientClassification *CodeValueData `json:"clientClassification,omitempty"`
	IsStaff              *bool          `json:"isStaff,omitempty"`

	OfficeID             *int64 `json:"officeId,omitempty"`
	OfficeName           string `json:"officeName,omitempty"`
	TransferToOfficeID   *int64 `json:"transferToOfficeId,omitempty"`
	TransferToOfficeName string `json:"transferToOfficeName,omitempty"`

	ImageID      *int64              `json:"imageId,omitempty"`
	ImagePresent *bool               `json:"imagePresent,omitempty"`
	StaffID      *int64              `json:"staffId,omitempty"`
	StaffName    string              `json:"staffName,omitempty"`
	Timeline     *ClientTimelineData `json:"timeline,omitempty"`

	SavingsProductID   *int64               `json:"savingsProductId,omitempty"`
	SavingsProductName string               `json:"savingsProductName,omitempty"`
	SavingsAccountID   *int64               `json:"savingsAccountId,omitempty"`
	LegalForm          *core.EnumOptionData `json:"legalForm,omitempty"`

	Groups []GroupData `json:"groups,omitempty"`

	// template options
	OfficeOptions                          []officedata.OfficeData `json:"officeOptions,omitempty"`
	StaffOptions                           []StaffData             `json:"staffOptions,omitempty"`
	Narrations                             []CodeValueData         `json:"narrations,omitempty"`
	GenderOptions                          []CodeValueData         `json:"genderOptions,omitempty"`
	ClientTypeOptions                      []CodeValueData         `json:"clientTypeOptions,omitempty"`
	ClientClassificationOptions            []CodeValueData         `json:"clientClassificationOptions,omitempty"`
	ClientNonPersonConstitutionOptions     []CodeValueData         `json:"clientNonPersonConstitutionOptions,omitempty"`
	ClientNonPersonMainBusinessLineOptions []CodeValueData         `json:"clientNonPersonMainBusinessLineOptions,omitempty"`
	ClientLegalFormOptions                 []core.EnumOptionData   `json:"clientLegalFormOptions,omitempty"`

	ClientNonPersonDetails *ClientNonPersonData `json:"clientNonPersonDetails,omitempty"`
	IsAddressEnabled       *bool                `json:"isAddressEnabled,omitempty"`

	DateFormat string `json:"dateFormat,omitempty"`
	Locale     string `json:"locale,omitempty"`
}

// GroupData is the minimal group reference used by ClientData.groups.
type GroupData struct {
	ID   *int64 `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

// StaffData is the minimal staff option used by ClientData.staffOptions.
type StaffData struct {
	ID          *int64 `json:"id,omitempty"`
	DisplayName string `json:"displayName,omitempty"`
}

// ClientEnumerations mirrors org.apache.fineract.portfolio.client.domain.ClientEnumerations.
func StatusEnumOption(s clientdomain.ClientStatus) *core.EnumOptionData {
	return &core.EnumOptionData{ID: int64(s.Value()), Code: s.Code(), Value: s.Label()}
}

func LegalFormEnumOption(lf clientdomain.LegalForm) *core.EnumOptionData {
	return &core.EnumOptionData{ID: int64(lf.Value()), Code: lf.Code(), Value: lf.String()}
}

func LegalFormOptions() []core.EnumOptionData {
	person := LegalFormEnumOption(clientdomain.LegalFormPerson)
	entity := LegalFormEnumOption(clientdomain.LegalFormEntity)
	return []core.EnumOptionData{*person, *entity}
}

// ClientDataInstance mirrors ClientData.instance used by ClientReadPlatformServiceImpl.
func ClientDataInstance(c *clientdomain.Client, genderName, clientTypeName, classificationName, staffName string) ClientData {
	status := StatusEnumOption(c.StatusValue())
	active := c.IsActive()
	d := ClientData{
		ID:               core.Int64Ptr(c.ID),
		AccountNo:        c.AccountNumber,
		ExternalID:       c.ExternalID.GetValue(),
		Status:           status,
		Active:           &active,
		ActivationDate:   c.ActivationDate,
		Firstname:        c.Firstname,
		Middlename:       c.Middlename,
		Lastname:         c.Lastname,
		Fullname:         c.Fullname,
		DisplayName:      c.DisplayName,
		MobileNo:         c.MobileNo,
		EmailAddress:     c.EmailAddress,
		DateOfBirth:      c.DateOfBirth,
		IsStaff:          &c.IsStaff,
		OfficeID:         core.Int64Ptr(c.OfficeID),
		OfficeName:       c.OfficeName,
		ImageID:          c.ImageID,
		StaffID:          c.StaffID,
		StaffName:        staffName,
		SavingsProductID: c.DefaultSavingsProduct,
		SavingsAccountID: c.DefaultSavingsAccount,
		Timeline: &ClientTimelineData{
			SubmittedOnDate: c.SubmittedOnDate,
			ActivatedOnDate: c.ActivationDate,
			ClosedOnDate:    c.ClosureDate,
		},
	}
	if c.GenderID != nil {
		d.Gender = CodeValueDataInstance(*c.GenderID, genderName)
	}
	if c.ClientTypeID != nil {
		d.ClientType = CodeValueDataInstance(*c.ClientTypeID, clientTypeName)
	}
	if c.ClientClassificationID != nil {
		d.ClientClassification = CodeValueDataInstance(*c.ClientClassificationID, classificationName)
	}
	if c.LegalForm != nil {
		if lf := clientdomain.LegalFormFromInt(c.LegalForm); lf != nil {
			d.LegalForm = LegalFormEnumOption(*lf)
		}
	}
	return d
}
