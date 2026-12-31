package service

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
	"github.com/jbkolaka/fineract-go/identity-access/internal/store/postgres"
	"github.com/jbkolaka/fineract-go/identity-access/internal/useradministration/exception"
)

const (
	paramPassword             = "password"
	paramRepeatPassword       = "repeatPassword"
	paramPasswordNeverExpires = "passwordNeverExpires"
	paramLoginRetriesEnabled  = "isLoginRetriesEnabled"
	paramPasswordResetAllowed = "isPasswordResetAllowed"
	paramSendPasswordToEmail  = "sendPasswordToEmail"
)

var userCreateSupported = map[string]bool{
	"username": true, "firstname": true, "lastname": true, "password": true, "repeatPassword": true,
	"email": true, "officeId": true, "notSelectedRoles": true, "roles": true, "sendPasswordToEmail": true,
	"staffId": true, paramPasswordNeverExpires: true, paramLoginRetriesEnabled: true, paramPasswordResetAllowed: true,
}

var userUpdateSupported = map[string]bool{
	"username": true, "firstname": true, "lastname": true, "password": true, "repeatPassword": true,
	"email": true, "officeId": true, "notSelectedRoles": true, "roles": true, "sendPasswordToEmail": true,
	"staffId": true, paramPasswordNeverExpires: true, paramLoginRetriesEnabled: true, paramPasswordResetAllowed: true,
	"passwordNeverExpire": true,
}

var changePasswordSupported = map[string]bool{
	paramPassword: true, paramRepeatPassword: true,
}

var roleSupported = map[string]bool{"id": true, "name": true, "description": true}

// UserDataValidator mirrors org.apache.fineract.useradministration.service.UserDataValidator.
type UserDataValidator struct {
	store *postgres.Store
}

func NewUserDataValidator(store *postgres.Store) *UserDataValidator {
	return &UserDataValidator{store: store}
}

func throwIfErrors(b *core.DataValidatorBuilder) error {
	if b.HasError() {
		return &core.PlatformApiDataValidationException{Errors: b.DataValidationErrors}
	}
	return nil
}

func (v *UserDataValidator) ValidateForCreate(cmd *core.JsonCommand) error {
	if cmd == nil {
		return &core.InvalidJsonException{}
	}
	if err := cmd.CheckForUnsupportedParameters(userCreateSupported); err != nil {
		return err
	}
	b := core.NewDataValidatorBuilder(nil).Resource("user")
	username := cmd.ExtractString("username")
	b = b.Reset().Parameter("username").Value(username).NotBlank().NotExceedingLengthOf(100)
	firstname := cmd.ExtractString("firstname")
	b = b.Reset().Parameter("firstname").Value(firstname).NotBlank().NotExceedingLengthOf(100)
	lastname := cmd.ExtractString("lastname")
	b = b.Reset().Parameter("lastname").Value(lastname).NotBlank().NotExceedingLengthOf(100)

	sendPasswordToEmail := cmd.ExtractBoolean(paramSendPasswordToEmail)
	if sendPasswordToEmail != nil {
		if *sendPasswordToEmail {
			email := cmd.ExtractString("email")
			b = b.Reset().Parameter("email").Value(email).NotBlank().NotExceedingLengthOf(254)
		} else if err := v.validatePassword(cmd, b); err != nil {
			return err
		}
	} else {
		b = b.Reset().Parameter(paramSendPasswordToEmail)
		b.FailWithExactCodeAndMessage("validation.msg.user.sendPasswordToEmail.must.be.true.or.false",
			"The parameter `sendPasswordToEmail` must be set as true or false.")
	}

	officeID := cmd.ExtractLong("officeId")
	b = b.Reset().Parameter("officeId").Value(officeID).NotNull().IntegerGreaterThanZero()

	if cmd.HasParameter("staffId") {
		staffID := cmd.ExtractLong("staffId")
		b = b.Reset().Parameter("staffId").Value(staffID).NotNull().IntegerGreaterThanZero()
	}
	if cmd.HasParameter(paramPasswordNeverExpires) {
		validateBooleanParam(cmd, b, "user", paramPasswordNeverExpires, true)
	}
	if cmd.HasParameter(paramLoginRetriesEnabled) {
		validateBooleanParam(cmd, b, "user", paramLoginRetriesEnabled, false)
	}
	if cmd.HasParameter(paramPasswordResetAllowed) {
		validateBooleanParam(cmd, b, "user", paramPasswordResetAllowed, false)
	}
	roles := arrayToStrings(cmd, "roles")
	b = b.Reset().Parameter("roles").Value(roles).JSONArrayNotEmpty(toAnySlice(roles))
	return throwIfErrors(b)
}

func (v *UserDataValidator) ValidateForUpdate(cmd *core.JsonCommand, authenticatedUser *security.AuthenticatedUser) error {
	if cmd == nil {
		return &core.InvalidJsonException{}
	}
	if err := cmd.CheckForUnsupportedParameters(userUpdateSupported); err != nil {
		return err
	}
	b := core.NewDataValidatorBuilder(nil).Resource("user")
	if cmd.HasParameter("officeId") {
		officeID := cmd.ExtractLong("officeId")
		b = b.Reset().Parameter("officeId").Value(officeID).NotNull().IntegerGreaterThanZero()
	}
	if cmd.HasParameter("staffId") {
		staffID := cmd.ExtractLong("staffId")
		b = b.Reset().Parameter("staffId").Value(staffID).IgnoreIfNull().LongGreaterThanZero()
	}
	if cmd.HasParameter("username") {
		b = b.Reset().Parameter("username").Value(cmd.ExtractString("username")).NotBlank().NotExceedingLengthOf(100)
	}
	if cmd.HasParameter("firstname") {
		b = b.Reset().Parameter("firstname").Value(cmd.ExtractString("firstname")).NotBlank().NotExceedingLengthOf(100)
	}
	if cmd.HasParameter("lastname") {
		b = b.Reset().Parameter("lastname").Value(cmd.ExtractString("lastname")).NotBlank().NotExceedingLengthOf(100)
	}
	if cmd.HasParameter("email") {
		b = b.Reset().Parameter("email").Value(cmd.ExtractString("email")).NotBlank().NotExceedingLengthOf(254)
	}
	if cmd.HasParameter("roles") {
		roles := arrayToStrings(cmd, "roles")
		b = b.Reset().Parameter("roles").Value(roles).JSONArrayNotEmpty(toAnySlice(roles))
	}
	if cmd.HasParameter(paramPassword) {
		if err := v.validatePassword(cmd, b); err != nil {
			return err
		}
	}
	if cmd.HasParameter("passwordNeverExpire") {
		validateBooleanParam(cmd, b, "user", "passwordNeverExpire", false)
	}
	if cmd.HasParameter(paramPasswordNeverExpires) {
		validateBooleanParam(cmd, b, "user", paramPasswordNeverExpires, true)
	}
	if cmd.HasParameter(paramLoginRetriesEnabled) {
		validateBooleanParam(cmd, b, "user", paramLoginRetriesEnabled, false)
	}
	if cmd.HasParameter(paramPasswordResetAllowed) {
		validateBooleanParam(cmd, b, "user", paramPasswordResetAllowed, false)
	}
	if err := throwIfErrors(b); err != nil {
		return err
	}
	return validateFieldLevelACL(cmd, authenticatedUser)
}

func (v *UserDataValidator) ValidateForChangePassword(cmd *core.JsonCommand, authenticatedUser *security.AuthenticatedUser) error {
	if cmd == nil {
		return &core.InvalidJsonException{}
	}
	if err := cmd.CheckForUnsupportedParameters(changePasswordSupported); err != nil {
		return err
	}
	b := core.NewDataValidatorBuilder(nil).Resource("user")
	if err := v.validatePassword(cmd, b); err != nil {
		return err
	}
	if err := throwIfErrors(b); err != nil {
		return err
	}
	return validateFieldLevelACL(cmd, authenticatedUser)
}

// validatePassword mirrors UserDataValidator.validatePassword.
func (v *UserDataValidator) validatePassword(cmd *core.JsonCommand, b *core.DataValidatorBuilder) error {
	password := cmd.ExtractString(paramPassword)
	repeatPassword := cmd.ExtractString(paramRepeatPassword)
	ctx := context.Background()
	policy, err := v.store.Query.GetActivePasswordValidationPolicy(ctx)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return exception.NewPasswordValidationPolicyNotFoundException()
		}
		return err
	}
	ok := true
	if re, err := regexp.Compile(policy.Regex); err == nil {
		ok = re.MatchString(password)
	}
	if !ok {
		b = b.Reset().Parameter(paramPassword).Value(password)
		b.FailWithExactCodeAndMessage("validation.msg.user.password.does.not.match.regexp",
			policy.Description, password, policy.Regex)
	}
	if strings.TrimSpace(password) != "" && password != repeatPassword {
		b = b.Reset().Parameter(paramPassword).Value(password)
		b.FailWithExactCodeAndMessage("validation.msg.user.repeatPassword.not.equal.to.password",
			"The parameter `repeatPassword` is not equal to password.", repeatPassword, password)
	}
	return nil
}

func validateBooleanParam(cmd *core.JsonCommand, b *core.DataValidatorBuilder, resource, param string, primitive bool) {
	v := cmd.ExtractBoolean(param)
	if v == nil {
		b = b.Reset().Parameter(param)
		b.FailWithExactCodeAndMessage("validation.msg."+resource+"."+param+".must.be.true.or.false",
			"The parameter `"+param+"` must be set as true or false.")
	}
	_ = primitive
}

// validateFieldLevelACL mirrors UserDataValidator.validateFieldLevelACL.
func validateFieldLevelACL(cmd *core.JsonCommand, authenticatedUser *security.AuthenticatedUser) error {
	if authenticatedUser == nil {
		return nil
	}
	if !authenticatedUser.HasAnyPermission("ALL_FUNCTIONS", "UPDATE_USER") {
		allowed := map[string]bool{paramPassword: true, paramRepeatPassword: true}
		bad := []string{}
		for k := range cmd.Value {
			if !allowed[k] {
				bad = append(bad, k)
			}
		}
		if len(bad) > 0 {
			return &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
				core.ParameterError("not.enough.permission.to.update.fields",
					"Current user has no permission to update fields", strings.Join(bad, ",")),
			}}
		}
	}
	return nil
}

// RoleDataValidator mirrors org.apache.fineract.useradministration.service.RoleDataValidator.
type RoleDataValidator struct{}

func NewRoleDataValidator() *RoleDataValidator { return &RoleDataValidator{} }

func (v *RoleDataValidator) ValidateForCreate(cmd *core.JsonCommand) error {
	if cmd == nil {
		return &core.InvalidJsonException{}
	}
	if err := cmd.CheckForUnsupportedParameters(roleSupported); err != nil {
		return err
	}
	b := core.NewDataValidatorBuilder(nil).Resource("role")
	b = b.Reset().Parameter("name").Value(cmd.ExtractString("name")).NotBlank().NotExceedingLengthOf(100)
	b = b.Reset().Parameter("description").Value(cmd.ExtractString("description")).NotBlank().NotExceedingLengthOf(500)
	return throwIfErrors(b)
}

func (v *RoleDataValidator) ValidateForUpdate(cmd *core.JsonCommand) error {
	if cmd == nil {
		return &core.InvalidJsonException{}
	}
	if err := cmd.CheckForUnsupportedParameters(roleSupported); err != nil {
		return err
	}
	b := core.NewDataValidatorBuilder(nil).Resource("role")
	if cmd.HasParameter("name") {
		b = b.Reset().Parameter("name").Value(cmd.ExtractString("name")).NotBlank().NotExceedingLengthOf(100)
	}
	if cmd.HasParameter("description") {
		b = b.Reset().Parameter("description").Value(cmd.ExtractString("description")).NotBlank().NotExceedingLengthOf(500)
	}
	return throwIfErrors(b)
}

func arrayToStrings(cmd *core.JsonCommand, param string) []string {
	raw, ok := cmd.Value[param]
	if !ok || raw == nil {
		return nil
	}
	arr, ok := raw.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(arr))
	for _, item := range arr {
		switch x := item.(type) {
		case string:
			out = append(out, strings.TrimSpace(x))
		case float64:
			if x == float64(int64(x)) {
				out = append(out, strconv.FormatInt(int64(x), 10))
			} else {
				out = append(out, strconv.FormatFloat(x, 'f', -1, 64))
			}
		case int64:
			out = append(out, strconv.FormatInt(x, 10))
		case int:
			out = append(out, strconv.Itoa(x))
		}
	}
	return out
}

func toAnySlice(items []string) []any {
	if items == nil {
		return nil
	}
	out := make([]any, len(items))
	for i, s := range items {
		out[i] = s
	}
	return out
}
