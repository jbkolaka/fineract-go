package data

import (
	"time"

	"github.com/jbkolaka/fineract-go/accounting/pkg/accounting/common"
)

// GLClosureData mirrors org.apache.fineract.accounting.closure.data.GLClosureData.
type GLClosureData struct {
	ID                    int64               `json:"id"`
	OfficeID              int64               `json:"officeId"`
	OfficeName            string              `json:"officeName,omitempty"`
	ClosingDate           *time.Time          `json:"closingDate,omitempty"`
	Deleted               bool                `json:"deleted"`
	CreatedDate           *time.Time          `json:"createdDate,omitempty"`
	LastUpdatedDate       *time.Time          `json:"lastUpdatedDate,omitempty"`
	CreatedByUserID       *int64              `json:"createdByUserId,omitempty"`
	CreatedByUsername     string              `json:"createdByUsername,omitempty"`
	LastUpdatedByUserID   *int64              `json:"lastUpdatedByUserId,omitempty"`
	LastUpdatedByUsername string              `json:"lastUpdatedByUsername,omitempty"`
	Comments              string              `json:"comments,omitempty"`
	AllowedOffices        []common.OfficeData `json:"allowedOffices,omitempty"`
}

type GLClosureCreateRequest struct {
	OfficeID    *int64 `json:"officeId"`
	ClosingDate string `json:"closingDate"`
	Comments    string `json:"comments"`
	Locale      string `json:"locale"`
	DateFormat  string `json:"dateFormat"`
}

type GLClosureCreateResponse struct {
	OfficeID   int64 `json:"officeId"`
	ResourceID int64 `json:"resourceId"`
}

type GLClosureUpdateRequest struct {
	Comments string `json:"comments"`
}

type GLClosureUpdateResponse struct {
	OfficeID   int64  `json:"officeId"`
	ResourceID int64  `json:"resourceId"`
	Comments   string `json:"comments,omitempty"`
}

type GLClosureDeleteResponse struct {
	OfficeID   int64 `json:"officeId"`
	ResourceID int64 `json:"resourceId"`
}
