// Package domain holds the translation of
// org.apache.fineract.portfolio.client.domain.Client, ClientStatus and LegalForm.
package domain

import (
	"strconv"
	"strings"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

// ClientStatus mirrors org.apache.fineract.portfolio.client.domain.ClientStatus.
type ClientStatus int

const (
	StatusInvalid            ClientStatus = 0
	StatusPending            ClientStatus = 100
	StatusActive             ClientStatus = 300
	StatusTransferInProgress ClientStatus = 303
	StatusTransferOnHold     ClientStatus = 304
	StatusClosed             ClientStatus = 600
	StatusRejected           ClientStatus = 700
	StatusWithdrawn          ClientStatus = 800
)

func ClientStatusFromInt(statusValue int) ClientStatus {
	switch statusValue {
	case 100:
		return StatusPending
	case 300:
		return StatusActive
	case 303:
		return StatusTransferInProgress
	case 304:
		return StatusTransferOnHold
	case 600:
		return StatusClosed
	case 700:
		return StatusRejected
	case 800:
		return StatusWithdrawn
	default:
		return StatusInvalid
	}
}

func ClientStatusFromString(clientString string) ClientStatus {
	if clientString == "" {
		return StatusInvalid
	}
	switch strings.ToLower(clientString) {
	case strings.ToLower(StatusPending.String()):
		return StatusPending
	case strings.ToLower(StatusActive.String()):
		return StatusActive
	case strings.ToLower(StatusTransferInProgress.String()):
		return StatusTransferInProgress
	case strings.ToLower(StatusWithdrawn.String()):
		return StatusWithdrawn
	case strings.ToLower(StatusClosed.String()):
		return StatusClosed
	case strings.ToLower(StatusTransferOnHold.String()):
		return StatusTransferOnHold
	case strings.ToLower(StatusRejected.String()):
		return StatusRejected
	}
	return StatusInvalid
}

func (s ClientStatus) Value() int { return int(s) }
func (s ClientStatus) String() string {
	switch s {
	case StatusPending:
		return "PENDING"
	case StatusActive:
		return "ACTIVE"
	case StatusTransferInProgress:
		return "TRANSFER_IN_PROGRESS"
	case StatusTransferOnHold:
		return "TRANSFER_ON_HOLD"
	case StatusClosed:
		return "CLOSED"
	case StatusRejected:
		return "REJECTED"
	case StatusWithdrawn:
		return "WITHDRAWN"
	default:
		return "INVALID"
	}
}
func (s ClientStatus) Code() string {
	switch s {
	case StatusPending:
		return "clientStatusType.pending"
	case StatusActive:
		return "clientStatusType.active"
	case StatusTransferInProgress:
		return "clientStatusType.transfer.in.progress"
	case StatusTransferOnHold:
		return "clientStatusType.transfer.on.hold"
	case StatusClosed:
		return "clientStatusType.closed"
	case StatusRejected:
		return "clientStatusType.rejected"
	case StatusWithdrawn:
		return "clientStatusType.withdraw"
	default:
		return "clientStatusType.invalid"
	}
}
func (s ClientStatus) Label() string {
	switch s {
	case StatusPending:
		return "Pending"
	case StatusActive:
		return "Active"
	case StatusTransferInProgress:
		return "Transfer in progress"
	case StatusTransferOnHold:
		return "Transfer on hold"
	case StatusClosed:
		return "Closed"
	case StatusRejected:
		return "Rejected"
	case StatusWithdrawn:
		return "Withdrawn"
	default:
		return "Invalid"
	}
}
func (s ClientStatus) HasStateOf(other ClientStatus) bool { return s == other }
func (s ClientStatus) IsPending() bool                    { return s == StatusPending }
func (s ClientStatus) IsActive() bool                     { return s == StatusActive }
func (s ClientStatus) IsClosed() bool                     { return s == StatusClosed }
func (s ClientStatus) IsRejected() bool                   { return s == StatusRejected }
func (s ClientStatus) IsWithdrawn() bool                  { return s == StatusWithdrawn }
func (s ClientStatus) IsTransferInProgress() bool         { return s == StatusTransferInProgress }
func (s ClientStatus) IsTransferOnHold() bool             { return s == StatusTransferOnHold }
func (s ClientStatus) IsUnderTransfer() bool {
	return s.IsTransferInProgress() || s.IsTransferOnHold()
}

// LegalForm mirrors org.apache.fineract.portfolio.client.domain.LegalForm.
type LegalForm int

const (
	LegalFormPerson LegalForm = 1
	LegalFormEntity LegalForm = 2
)

func LegalFormFromInt(v *int) *LegalForm {
	if v == nil {
		return nil
	}
	switch *v {
	case 1:
		lf := LegalFormPerson
		return &lf
	case 2:
		lf := LegalFormEntity
		return &lf
	default:
		return nil
	}
}

func (l LegalForm) Value() int { return int(l) }
func (l LegalForm) Code() string {
	if l == LegalFormEntity {
		return "legalFormType.entity"
	}
	return "legalFormType.person"
}
func (l LegalForm) Label() string {
	if l == LegalFormEntity {
		return "Entity"
	}
	return "Person"
}
func (l LegalForm) String() string { return l.Label() }
func (l LegalForm) IsPerson() bool { return l == LegalFormPerson }
func (l LegalForm) IsEntity() bool { return l == LegalFormEntity }

// Client mirrors org.apache.fineract.portfolio.client.domain.Client.
type Client struct {
	ID                     int64
	AccountNumber          string
	ExternalID             core.ExternalId
	Status                 int
	SubStatusID            *int64
	ActivationDate         *time.Time
	OfficeJoiningDate      *time.Time
	OfficeID               int64
	OfficeName             string
	OfficeHierarchy        string
	OfficeOpeningDate      *time.Time
	TransferToOfficeID     *int64
	StaffID                *int64
	Firstname              string
	Middlename             string
	Lastname               string
	Fullname               string
	DisplayName            string
	MobileNo               string
	EmailAddress           string
	IsStaff                bool
	GenderID               *int64
	DateOfBirth            *time.Time
	ImageID                *int64
	ClosureReasonID        *int64
	ClosureDate            *time.Time
	ClosedBy               *int64
	SubmittedOnDate        *time.Time
	SubmittedOnUserID      *int64
	ActivatedBy            *int64
	DefaultSavingsProduct  *int64
	DefaultSavingsAccount  *int64
	ClientTypeID           *int64
	ClientClassificationID *int64
	RejectionReasonID      *int64
	RejectionDate          *time.Time
	RejectedBy             *int64
	WithdrawalReasonID     *int64
	WithdrawalDate         *time.Time
	WithdrawnBy            *int64
	ReactivateDate         *time.Time
	ReactivatedBy          *int64
	LegalForm              *int
	ReopenedDate           *time.Time
	ReopenedBy             *int64
}

// DeriveDisplayName mirrors Client.deriveDisplayName.
func (c *Client) DeriveDisplayName() {
	if strings.TrimSpace(c.Fullname) != "" {
		c.DisplayName = c.Fullname
		return
	}
	var nameBuilder strings.Builder
	legalFormPerson := c.LegalForm == nil || LegalFormFromInt(c.LegalForm) == nil || LegalFormFromInt(c.LegalForm).IsPerson()
	if legalFormPerson {
		if strings.TrimSpace(c.Firstname) != "" {
			nameBuilder.WriteString(c.Firstname)
		}
		if strings.TrimSpace(c.Middlename) != "" {
			if nameBuilder.Len() > 0 {
				nameBuilder.WriteByte(' ')
			}
			nameBuilder.WriteString(c.Middlename)
		}
		if strings.TrimSpace(c.Lastname) != "" {
			if nameBuilder.Len() > 0 {
				nameBuilder.WriteByte(' ')
			}
			nameBuilder.WriteString(c.Lastname)
		}
	}
	c.DisplayName = nameBuilder.String()
}

func (c *Client) StatusValue() ClientStatus {
	return ClientStatusFromInt(c.Status)
}
func (c *Client) IsActive() bool             { return c.StatusValue().IsActive() }
func (c *Client) IsClosed() bool             { return c.StatusValue().IsClosed() }
func (c *Client) IsPending() bool            { return c.StatusValue().IsPending() }
func (c *Client) IsNotPending() bool         { return !c.IsPending() }
func (c *Client) IsRejected() bool           { return c.StatusValue().IsRejected() }
func (c *Client) IsWithdrawn() bool          { return c.StatusValue().IsWithdrawn() }
func (c *Client) IsTransferInProgress() bool { return c.StatusValue().IsTransferInProgress() }
func (c *Client) IsTransferOnHold() bool     { return c.StatusValue().IsTransferOnHold() }
func (c *Client) IsTransferInProgressOrOnHold() bool {
	return c.IsTransferInProgress() || c.IsTransferOnHold()
}

func (c *Client) OfficeIDValue() int64         { return c.OfficeID }
func (c *Client) OfficeNameValue() string      { return c.OfficeName }
func (c *Client) OfficeHierarchyValue() string { return c.OfficeHierarchy }
func (c *Client) StaffIDValue() *int64         { return c.StaffID }
func (c *Client) GenderIDValue() *int64        { return c.GenderID }

func (c *Client) IsOfficeOpeningDateAfter(activationDate *time.Time) bool {
	if c.OfficeOpeningDate == nil || activationDate == nil {
		return false
	}
	return c.OfficeOpeningDate.After(*activationDate)
}

// RequireNotActive mirrors Client.requireNotActive.
func (c *Client) RequireNotActive(activationDate *time.Time) error {
	if c.IsActive() {
		dateStr := ""
		if activationDate != nil {
			dateStr = activationDate.Format("2006-01-02")
		}
		return &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("error.msg.clients.already.active",
				"Cannot activate client. Client is already active.", "activationDate", dateStr),
		}}
	}
	return nil
}

// Activate mirrors Client.activate.
func (c *Client) Activate(currentUserID *int64, activationDate *time.Time) error {
	if err := c.RequireNotActive(activationDate); err != nil {
		return err
	}
	c.ActivationDate = activationDate
	c.ActivatedBy = currentUserID
	c.OfficeJoiningDate = activationDate
	c.Status = StatusActive.Value()
	c.ClosureDate = nil
	c.ClosureReasonID = nil
	c.ClosedBy = nil
	return nil
}

// Close mirrors Client.close.
func (c *Client) Close(currentUserID *int64, closureReasonID *int64, closureDate *time.Time) {
	c.ClosureReasonID = closureReasonID
	c.ClosureDate = closureDate
	c.ClosedBy = currentUserID
	c.Status = StatusClosed.Value()
}

// Reject mirrors Client.reject.
func (c *Client) Reject(currentUserID *int64, rejectionReasonID *int64, rejectionDate *time.Time) {
	c.RejectionReasonID = rejectionReasonID
	c.RejectionDate = rejectionDate
	c.RejectedBy = currentUserID
	c.Status = StatusRejected.Value()
}

// Withdraw mirrors Client.withdraw.
func (c *Client) Withdraw(currentUserID *int64, withdrawalReasonID *int64, withdrawalDate *time.Time) {
	c.WithdrawalReasonID = withdrawalReasonID
	c.WithdrawalDate = withdrawalDate
	c.WithdrawnBy = currentUserID
	c.Status = StatusWithdrawn.Value()
}

// ReActivate mirrors Client.reActivate.
func (c *Client) ReActivate(currentUserID *int64, reactivateDate *time.Time) {
	c.ClosureDate = nil
	c.ClosureReasonID = nil
	c.ReactivateDate = reactivateDate
	c.ReactivatedBy = currentUserID
	c.Status = StatusPending.Value()
}

// ReOpened mirrors Client.reOpened.
func (c *Client) ReOpened(currentUserID *int64, reopenedDate *time.Time) {
	c.ReopenedDate = reopenedDate
	c.ReopenedBy = currentUserID
	c.Status = StatusPending.Value()
}

// SetLegalForm mirrors Client.setLegalForm.
func (c *Client) SetLegalForm(legalForm *int) { c.LegalForm = legalForm }

// ResetDerivedNames mirrors Client.resetDerivedNames.
func (c *Client) ResetDerivedNames(legalForm LegalForm) {
	if legalForm.IsPerson() {
		c.Fullname = ""
	} else if legalForm.IsEntity() {
		c.Firstname = ""
		c.Lastname = ""
		c.DisplayName = ""
	}
}

// AccountNumberFromID mirrors AccountNumberGenerator default account number:
// StringUtils.leftPad(id, 9, '0').
func AccountNumberFromID(id int64) string {
	s := strconv.FormatInt(id, 10)
	if len(s) >= 9 {
		return s
	}
	return strings.Repeat("0", 9-len(s)) + s
}

// Exceptions translated from org.apache.fineract.portfolio.client.exception.

type ClientNotFoundException struct {
	ID         *int64
	ExternalID *string
}

func (e *ClientNotFoundException) Error() string {
	if e.ExternalID != nil {
		return "Client with identifier " + *e.ExternalID + " does not exist"
	}
	if e.ID != nil {
		return "Client with identifier " + strconv.FormatInt(*e.ID, 10) + " does not exist"
	}
	return "Client not found with basic details."
}
func (e *ClientNotFoundException) Status() int { return 404 }
func (e *ClientNotFoundException) GlobalErrorResponse() core.ApiGlobalErrorResponse {
	var args []any
	if e.ID != nil {
		args = append(args, *e.ID)
	} else if e.ExternalID != nil {
		args = append(args, *e.ExternalID)
	}
	return core.NewGlobalErrorResponse(404, "error.msg.client.id.invalid", e.Error(), e.Error(),
		[]core.ApiParameterError{core.GeneralError("error.msg.client.id.invalid", e.Error(), args...)})
}

func NewClientNotFoundException(id int64) *ClientNotFoundException {
	return &ClientNotFoundException{ID: &id}
}

func NewClientNotFoundByExternalID(externalID string) *ClientNotFoundException {
	return &ClientNotFoundException{ExternalID: &externalID}
}

type ClientMustBePendingToBeDeletedException struct{ ClientID int64 }

func (e *ClientMustBePendingToBeDeletedException) Error() string {
	return "Client with identifier " + strconv.FormatInt(e.ClientID, 10) + " cannot be deleted as it is not in Pending state."
}
func (e *ClientMustBePendingToBeDeletedException) Status() int { return 403 }
func (e *ClientMustBePendingToBeDeletedException) GlobalErrorResponse() core.ApiGlobalErrorResponse {
	return core.NewGlobalErrorResponse(403, "validation.msg.domain.rule.violation",
		"Request was understood but caused a domain rule violation.",
		"Errors contain reason for domain rule violation.",
		[]core.ApiParameterError{core.GeneralError("error.msg.clients.cannot.be.deleted", e.Error(), e.ClientID)})
}

type ClientActiveForUpdateException struct {
	ClientID      int64
	ParameterName string
}

func (e *ClientActiveForUpdateException) Error() string {
	return "The Client with id `" + strconv.FormatInt(e.ClientID, 10) + "` is active,can't update parameter " + e.ParameterName
}
func (e *ClientActiveForUpdateException) Status() int { return 403 }
func (e *ClientActiveForUpdateException) GlobalErrorResponse() core.ApiGlobalErrorResponse {
	return core.NewGlobalErrorResponse(403, "validation.msg.domain.rule.violation",
		"Request was understood but caused a domain rule violation.",
		"Errors contain reason for domain rule violation.",
		[]core.ApiParameterError{core.GeneralError(
			"error.msg.client.active.for.update.parameter."+e.ParameterName, e.Error(), e.ClientID, e.ParameterName)})
}

type InvalidClientStateTransitionException struct {
	Action             string
	PostFix            string
	DefaultUserMessage string
	Args               []any
}

func (e *InvalidClientStateTransitionException) Error() string { return e.DefaultUserMessage }
func (e *InvalidClientStateTransitionException) Status() int   { return 403 }
func (e *InvalidClientStateTransitionException) GlobalErrorResponse() core.ApiGlobalErrorResponse {
	code := "error.msg.client." + e.Action + "." + e.PostFix
	return core.NewGlobalErrorResponse(403, "validation.msg.domain.rule.violation",
		"Request was understood but caused a domain rule violation.",
		"Errors contain reason for domain rule violation.",
		[]core.ApiParameterError{core.GeneralError(code, e.DefaultUserMessage, e.Args...)})
}

type CodeValueNotFoundException struct {
	CodeName string
	ID       int64
}

func (e *CodeValueNotFoundException) Error() string {
	return "Code value with identifier " + strconv.FormatInt(e.ID, 10) +
		" does not exist for a code with name " + e.CodeName
}
func (e *CodeValueNotFoundException) Status() int { return 404 }
func (e *CodeValueNotFoundException) GlobalErrorResponse() core.ApiGlobalErrorResponse {
	return core.NewGlobalErrorResponse(404, "error.msg.codevalue.codename.id.combination.invalid",
		e.Error(), e.Error(),
		[]core.ApiParameterError{core.GeneralError("error.msg.codevalue.codename.id.combination.invalid", e.Error(), e.ID, e.CodeName)})
}

type StaffNotFoundException struct{ ID int64 }

func (e *StaffNotFoundException) Error() string {
	return "Staff with identifier " + strconv.FormatInt(e.ID, 10) + " does not exist"
}
func (e *StaffNotFoundException) Status() int { return 404 }
func (e *StaffNotFoundException) GlobalErrorResponse() core.ApiGlobalErrorResponse {
	return core.NewGlobalErrorResponse(404, "error.msg.staff.id.invalid", e.Error(), e.Error(),
		[]core.ApiParameterError{core.GeneralError("error.msg.staff.id.invalid", e.Error(), e.ID)})
}
