package data

import (
	"strings"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

// OfficeData mirrors org.apache.fineract.organisation.office.data.OfficeData.
type OfficeData struct {
	ID             *int64       `json:"id,omitempty"`
	Name           string       `json:"name,omitempty"`
	NameDecorated  string       `json:"nameDecorated,omitempty"`
	ExternalID     *string      `json:"externalId,omitempty"`
	OpeningDate    *time.Time   `json:"openingDate,omitempty"`
	Hierarchy      string       `json:"hierarchy,omitempty"`
	ParentID       *int64       `json:"parentId,omitempty"`
	ParentName     string       `json:"parentName,omitempty"`
	AllowedParents []OfficeData `json:"allowedParents,omitempty"`

	// import fields
	RowIndex   *int   `json:"-"`
	Locale     string `json:"locale,omitempty"`
	DateFormat string `json:"dateFormat,omitempty"`
}

func Dropdown(id int64, name, nameDecorated string) OfficeData {
	return OfficeData{ID: &id, Name: name, NameDecorated: nameDecorated}
}

func Template(parentLookups []OfficeData, defaultOpeningDate time.Time) OfficeData {
	return OfficeData{OpeningDate: &defaultOpeningDate, AllowedParents: parentLookups}
}

func AppendedTemplate(office OfficeData, allowedParents []OfficeData) OfficeData {
	office.AllowedParents = allowedParents
	return office
}

func (d OfficeData) HasIdentifyOf(id int64) bool {
	return d.ID != nil && *d.ID == id
}

// NameDecoratedFromHierarchy mirrors OfficeReadPlatformServiceImpl.nameDecoratedBaseOnHierarchy:
// SUBSTRING('....', 1, (LENGTH(hierarchy) - LENGTH(REPLACE(hierarchy, '.', ”)) - 1) * 4) + name
func NameDecoratedFromHierarchy(hierarchy, name string) string {
	dots := strings.Count(hierarchy, ".")
	indent := (dots - 1) * 4
	if indent < 0 {
		indent = 0
	}
	return strings.Repeat(".", indent) + name
}

// OfficeCreateRequest mirrors org.apache.fineract.organisation.office.data.OfficeCreateRequest.
type OfficeCreateRequest struct {
	Name        string
	ParentID    *int64
	OpeningDate string
	ExternalID  string
	DateFormat  string
	Locale      string
}

var OfficeCreateRequestParams = map[string]bool{
	"name": true, "parentId": true, "openingDate": true, "externalId": true,
	"dateFormat": true, "locale": true,
}

func (r *OfficeCreateRequest) FromCommand(cmd *core.JsonCommand) error {
	if err := cmd.CheckForUnsupportedParameters(OfficeCreateRequestParams); err != nil {
		return err
	}
	r.Name = cmd.ExtractString("name")
	r.ParentID = cmd.ExtractLong("parentId")
	r.OpeningDate = cmd.ExtractString("openingDate")
	r.ExternalID = cmd.ExtractString("externalId")
	r.DateFormat = cmd.ExtractString("dateFormat")
	r.Locale = cmd.ExtractString("locale")
	return r.Validate()
}

// Validate mirrors the bean-validation annotations on OfficeCreateRequest.
func (r OfficeCreateRequest) Validate() error {
	v := core.NewDataValidatorBuilder(nil).Resource("office")
	v.Parameter("name").Value(r.Name).NotBlank().NotExceedingLengthOf(100)
	v.Parameter("parentId").Value(r.ParentID).NotNull().LongGreaterThanZero()
	v.Parameter("openingDate").Value(r.OpeningDate).NotBlank()
	if r.ExternalID != "" {
		v.Parameter("externalId").Value(r.ExternalID).NotExceedingLengthOf(100)
	}
	if v.HasError() {
		return &core.PlatformApiDataValidationException{Errors: v.DataValidationErrors}
	}
	return nil
}

// OfficeUpdateRequest mirrors org.apache.fineract.organisation.office.data.OfficeUpdateRequest.
type OfficeUpdateRequest struct {
	ID          int64
	Name        string
	ParentID    *int64
	OpeningDate string
	ExternalID  string
	DateFormat  string
	Locale      string
}

var OfficeUpdateRequestParams = map[string]bool{
	"name": true, "parentId": true, "openingDate": true, "externalId": true,
	"dateFormat": true, "locale": true,
}

func (r *OfficeUpdateRequest) FromCommand(cmd *core.JsonCommand) error {
	if err := cmd.CheckForUnsupportedParameters(OfficeUpdateRequestParams); err != nil {
		return err
	}
	r.Name = cmd.ExtractString("name")
	r.ParentID = cmd.ExtractLong("parentId")
	r.OpeningDate = cmd.ExtractString("openingDate")
	r.ExternalID = cmd.ExtractString("externalId")
	r.DateFormat = cmd.ExtractString("dateFormat")
	r.Locale = cmd.ExtractString("locale")
	return r.Validate()
}

func (r OfficeUpdateRequest) Validate() error {
	v := core.NewDataValidatorBuilder(nil).Resource("office")
	if r.Name != "" {
		v.Parameter("name").Value(r.Name).NotBlank().NotExceedingLengthOf(100)
	}
	if r.ParentID != nil {
		v.Parameter("parentId").Value(*r.ParentID).LongGreaterThanZero()
	}
	if r.OpeningDate != "" {
		v.Parameter("openingDate").Value(r.OpeningDate).NotBlank()
	}
	if r.ExternalID != "" {
		v.Parameter("externalId").Value(r.ExternalID).NotExceedingLengthOf(100)
	}
	if v.HasError() {
		return &core.PlatformApiDataValidationException{Errors: v.DataValidationErrors}
	}
	return nil
}

// OfficeCreateResponse mirrors OfficeCreateResponse.
type OfficeCreateResponse struct {
	OfficeID   int64 `json:"officeId"`
	ResourceID int64 `json:"resourceId"`
}

// OfficeUpdateResponse mirrors OfficeUpdateResponse.
type OfficeUpdateResponse struct {
	OfficeID   int64          `json:"officeId"`
	ResourceID int64          `json:"resourceId"`
	Changes    map[string]any `json:"changes,omitempty"`
}
