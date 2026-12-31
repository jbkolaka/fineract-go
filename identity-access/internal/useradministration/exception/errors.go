// Package exception holds the Go translation of org.apache.fineract.useradministration.exception
// and related security errors.
package exception

import (
	"strconv"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

type UserNotFoundException struct {
	ID       *int64
	Username *string
}

func NewUserNotFoundException(id int64) *UserNotFoundException {
	return &UserNotFoundException{ID: &id}
}
func NewUserNotFoundByUsername(username string) *UserNotFoundException {
	return &UserNotFoundException{Username: &username}
}

func (e *UserNotFoundException) Error() string {
	if e.Username != nil {
		return "User with name '" + *e.Username + "' does not exist"
	}
	if e.ID != nil {
		return "User with ID " + strconv.FormatInt(*e.ID, 10) + " does not exist"
	}
	return "User does not exist"
}
func (e *UserNotFoundException) Status() int { return 404 }
func (e *UserNotFoundException) GlobalErrorResponse() core.ApiGlobalErrorResponse {
	if e.Username != nil {
		return core.NewGlobalErrorResponse(404, "error.msg.user.name.not.found", e.Error(), e.Error(),
			[]core.ApiParameterError{core.GeneralError("error.msg.user.name.not.found", e.Error(), *e.Username)})
	}
	var id int64
	if e.ID != nil {
		id = *e.ID
	}
	return core.NewGlobalErrorResponse(404, "error.msg.user.id.invalid", e.Error(), e.Error(),
		[]core.ApiParameterError{core.GeneralError("error.msg.user.id.invalid", e.Error(), id)})
}

type RoleNotFoundException struct {
	ID   *int64
	Name *string
}

func NewRoleNotFoundException(id int64) *RoleNotFoundException {
	return &RoleNotFoundException{ID: &id}
}

func (e *RoleNotFoundException) Error() string {
	if e.Name != nil {
		return "Role with name " + *e.Name + " does not exist"
	}
	var id int64
	if e.ID != nil {
		id = *e.ID
	}
	return "Role with identifier " + strconv.FormatInt(id, 10) + " does not exist"
}
func (e *RoleNotFoundException) Status() int { return 404 }
func (e *RoleNotFoundException) GlobalErrorResponse() core.ApiGlobalErrorResponse {
	if e.Name != nil {
		return core.NewGlobalErrorResponse(404, "error.msg.role.name.invalid", e.Error(), e.Error(),
			[]core.ApiParameterError{core.GeneralError("error.msg.role.name.invalid", e.Error(), *e.Name)})
	}
	var id int64
	if e.ID != nil {
		id = *e.ID
	}
	return core.NewGlobalErrorResponse(404, "error.msg.role.id.invalid", e.Error(), e.Error(),
		[]core.ApiParameterError{core.GeneralError("error.msg.role.id.invalid", e.Error(), id)})
}

type RoleAssociatedException struct {
	Code string
	ID   int64
}

func NewRoleAssociatedException(code, msg string) *RoleAssociatedException {
	return &RoleAssociatedException{Code: code}
}

func (e *RoleAssociatedException) Error() string {
	return "Role with identifier " + strconv.FormatInt(e.ID, 10) + " associated with users"
}
func (e *RoleAssociatedException) Status() int { return 403 }
func (e *RoleAssociatedException) GlobalErrorResponse() core.ApiGlobalErrorResponse {
	return core.NewGlobalErrorResponse(403, "validation.msg.domain.rule.violation",
		"Request was understood but caused a domain rule violation.",
		"Errors contain reason for domain rule violation.",
		[]core.ApiParameterError{core.GeneralError(e.Code, e.Error(), e.ID)})
}

type PermissionNotFoundException struct{ Code string }

func NewPermissionNotFoundException(code string) *PermissionNotFoundException {
	return &PermissionNotFoundException{Code: code}
}

func (e *PermissionNotFoundException) Error() string {
	return "Permission with Code " + e.Code + " does not exist"
}
func (e *PermissionNotFoundException) Status() int { return 404 }
func (e *PermissionNotFoundException) GlobalErrorResponse() core.ApiGlobalErrorResponse {
	return core.NewGlobalErrorResponse(404, "error.msg.permission.code.invalid", e.Error(), e.Error(),
		[]core.ApiParameterError{core.GeneralError("error.msg.permission.code.invalid", e.Error(), e.Code)})
}

type PasswordValidationPolicyNotFoundException struct{ ID *int64 }

func NewPasswordValidationPolicyNotFoundException() *PasswordValidationPolicyNotFoundException {
	return &PasswordValidationPolicyNotFoundException{}
}

func (e *PasswordValidationPolicyNotFoundException) Error() string {
	if e.ID != nil {
		return "Password Validation Policy with identifier " + strconv.FormatInt(*e.ID, 10) + " does not exist"
	}
	return "An active password validation policy was not found"
}
func (e *PasswordValidationPolicyNotFoundException) Status() int { return 404 }
func (e *PasswordValidationPolicyNotFoundException) GlobalErrorResponse() core.ApiGlobalErrorResponse {
	if e.ID != nil {
		return core.NewGlobalErrorResponse(404, "error.msg.password.validation.policy.id.invalid", e.Error(), e.Error(),
			[]core.ApiParameterError{core.GeneralError("error.msg.password.validation.policy.id.invalid", e.Error(), *e.ID)})
	}
	return core.NewGlobalErrorResponse(404, "error.msg.password.validation.policy.not.found", e.Error(), e.Error(),
		[]core.ApiParameterError{core.GeneralError("error.msg.password.validation.policy.not.found", e.Error())})
}

func NewStaffNotFoundException(id int64) *StaffNotFoundException {
	return &StaffNotFoundException{ID: id}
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

func NewOfficeNotFoundException(id int64) *OfficeNotFoundException {
	return &OfficeNotFoundException{ID: id}
}

type OfficeNotFoundException struct{ ID int64 }

func (e *OfficeNotFoundException) Error() string {
	return "Office with identifier " + strconv.FormatInt(e.ID, 10) + " does not exist"
}
func (e *OfficeNotFoundException) Status() int { return 404 }
func (e *OfficeNotFoundException) GlobalErrorResponse() core.ApiGlobalErrorResponse {
	return core.NewGlobalErrorResponse(404, "error.msg.office.id.invalid", e.Error(), e.Error(),
		[]core.ApiParameterError{core.GeneralError("error.msg.office.id.invalid", e.Error(), e.ID)})
}

func NewPasswordMustBeDifferentException() *PasswordMustBeDifferentException {
	return &PasswordMustBeDifferentException{}
}

type PasswordMustBeDifferentException struct{}

func (e *PasswordMustBeDifferentException) Error() string {
	return "The new password must be different from the current password"
}
func (e *PasswordMustBeDifferentException) Status() int { return 400 }
func (e *PasswordMustBeDifferentException) GlobalErrorResponse() core.ApiGlobalErrorResponse {
	return core.NewGlobalErrorResponse(400, "validation.msg.validation.errors.exist", "Validation errors exist.",
		"Validation errors exist.",
		[]core.ApiParameterError{core.GeneralError("error.msg.password.must.be.different", e.Error())})
}

func NewPasswordPreviouslyUsedException() *PasswordPreviouslyUsedException {
	return &PasswordPreviouslyUsedException{}
}

type PasswordPreviouslyUsedException struct{}

func (e *PasswordPreviouslyUsedException) Error() string {
	return "The submitted password has already been used in the past"
}
func (e *PasswordPreviouslyUsedException) Status() int { return 400 }
func (e *PasswordPreviouslyUsedException) GlobalErrorResponse() core.ApiGlobalErrorResponse {
	return core.NewGlobalErrorResponse(400, "validation.msg.validation.errors.exist", "Validation errors exist.",
		"Validation errors exist.",
		[]core.ApiParameterError{core.GeneralError("error.msg.password.already.used", e.Error())})
}
