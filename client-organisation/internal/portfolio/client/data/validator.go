package data

import (
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/core"

	officedomain "github.com/jbkolaka/fineract-go/client-organisation/pkg/organisation/office/domain"
	clientapi "github.com/jbkolaka/fineract-go/client-organisation/pkg/portfolio/client/api"
)

const defaultPhoneRegex = `^\+?[0-9]{7,15}$`

// ClientDataValidator mirrors org.apache.fineract.portfolio.client.data.ClientDataValidator.
type ClientDataValidator struct {
	PhoneRegex string
}

func NewClientDataValidator() *ClientDataValidator {
	return &ClientDataValidator{PhoneRegex: defaultPhoneRegex}
}

func businessLocalDate() time.Time {
	now := time.Now().UTC()
	return core.Date(now.Year(), now.Month(), now.Day())
}

func (v *ClientDataValidator) throwIfErrors(b *core.DataValidatorBuilder) error {
	if b.HasError() {
		return &core.PlatformApiDataValidationException{Errors: b.DataValidationErrors}
	}
	return nil
}

func (v *ClientDataValidator) checkUnsupported(cmd *core.JsonCommand, supported map[string]bool) error {
	return cmd.CheckForUnsupportedParameters(supported)
}

func (v *ClientDataValidator) checkNestedUnsupported(cmd *core.JsonCommand, param string, supported map[string]bool) error {
	raw, ok := cmd.Value[param]
	if !ok || raw == nil {
		return nil
	}
	nested, ok := raw.(map[string]any)
	if !ok {
		return nil
	}
	for key := range nested {
		if !supported[key] {
			return &core.UnsupportedParameterException{UnsupportedParameters: []string{key}}
		}
	}
	return nil
}

func hasNested(cmd *core.JsonCommand, param, key string) bool {
	raw, ok := cmd.Value[param]
	if !ok || raw == nil {
		return false
	}
	nested, ok := raw.(map[string]any)
	if !ok {
		return false
	}
	_, found := nested[key]
	return found
}

func nestedString(cmd *core.JsonCommand, param, key string) string {
	raw, ok := cmd.Value[param]
	if !ok || raw == nil {
		return ""
	}
	nested, ok := raw.(map[string]any)
	if !ok {
		return ""
	}
	if s, ok := nested[key].(string); ok {
		return s
	}
	return ""
}

// ValidateForCreate mirrors ClientDataValidator.validateForCreate.
func (v *ClientDataValidator) ValidateForCreate(cmd *core.JsonCommand) error {
	if err := v.checkUnsupported(cmd, clientapi.ClientCreateRequestDataParameters); err != nil {
		return err
	}
	if err := v.checkNestedUnsupported(cmd, clientapi.ClientNonPersonDetailsParamName,
		clientapi.ClientNonPersonCreateRequestDataParameters); err != nil {
		return err
	}

	b := core.NewDataValidatorBuilder(nil).Resource(clientapi.ClientResourceName)

	officeID := cmd.ExtractLong(clientapi.OfficeIDParamName)
	b = b.Reset().Parameter(clientapi.OfficeIDParamName).Value(officeID).NotNull().LongGreaterThanZero()

	if cmd.HasParameter(clientapi.GroupIDParamName) {
		groupID := cmd.ExtractLong(clientapi.GroupIDParamName)
		b = b.Reset().Parameter(clientapi.GroupIDParamName).Value(groupID).NotNull().LongGreaterThanZero()
	}
	if cmd.HasParameter(clientapi.StaffIDParamName) {
		staffID := cmd.ExtractLong(clientapi.StaffIDParamName)
		b = b.Reset().Parameter(clientapi.StaffIDParamName).Value(staffID).IgnoreIfNull().LongGreaterThanZero()
	}
	if cmd.HasParameter(clientapi.AccountNoParamName) {
		accountNo := cmd.ExtractString(clientapi.AccountNoParamName)
		b = b.Reset().Parameter(clientapi.AccountNoParamName).Value(accountNo).NotBlank().NotExceedingLengthOf(20)
	}
	if cmd.HasParameter(clientapi.SavingsProductIDParamName) {
		savingsProductID := cmd.ExtractLong(clientapi.SavingsProductIDParamName)
		b = b.Reset().Parameter(clientapi.SavingsProductIDParamName).Value(savingsProductID).IgnoreIfNull().LongGreaterThanZero()
	}

	if isFullnameProvided(cmd) || isIndividualNameProvided(cmd) {
		if isFullnameProvided(cmd) && !isIndividualNameProvided(cmd) {
			v.fullnameCannotBeBlank(cmd, &b)
		}
		if isIndividualNameProvided(cmd) && !isFullnameProvided(cmd) {
			v.validateRequiredIndividualNamePartsExist(cmd, &b)
		}
		if isFullnameProvided(cmd) && isIndividualNameProvided(cmd) {
			v.validateIndividualNamePartsCannotBeUsedWithFullname(cmd, &b)
		}
	} else {
		if isFullnameParameterPassed(cmd) || isIndividualNamePartParameterPassed(cmd) {
			if isFullnameParameterPassed(cmd) && !isIndividualNamePartParameterPassed(cmd) {
				v.fullnameCannotBeBlank(cmd, &b)
			}
			if isIndividualNamePartParameterPassed(cmd) && !isFullnameParameterPassed(cmd) {
				v.validateRequiredIndividualNamePartsExist(cmd, &b)
			}
			if isFullnameParameterPassed(cmd) && isIndividualNamePartParameterPassed(cmd) {
				b = b.Reset().Parameter(clientapi.IDParamName)
				b.FailWithCode(".no.name.details.passed")
			}
		} else {
			b = b.Reset().Parameter(clientapi.IDParamName)
			b.FailWithCode(".no.name.details.passed")
		}
	}

	if cmd.HasParameter(clientapi.ExternalIDParamName) {
		externalID := cmd.ExtractString(clientapi.ExternalIDParamName)
		b = b.Reset().Parameter(clientapi.ExternalIDParamName).Value(externalID).IgnoreIfNull().NotExceedingLengthOf(100)
	}
	if cmd.HasParameter(clientapi.MobileNoParamName) {
		mobileNo := cmd.ExtractString(clientapi.MobileNoParamName)
		b = b.Reset().Parameter(clientapi.MobileNoParamName).Value(mobileNo).IgnoreIfNull().
			MatchesRegularExpression(v.PhoneRegex).NotExceedingLengthOf(50)
	}

	active := cmd.ExtractBoolean(clientapi.ActiveParamName)
	if active != nil {
		if *active {
			joinedDate, err := cmd.LocalDate(clientapi.ActivationDateParamName)
			if err != nil {
				return err
			}
			b = b.Reset().Parameter(clientapi.ActivationDateParamName).Value(joinedDate).NotNull()
		}
	} else {
		b = b.Reset().Parameter(clientapi.ActiveParamName).Value(active).TrueOrFalseRequired(false)
	}

	var submittedOnDate *time.Time
	if cmd.HasParameter(clientapi.SubmittedOnDateParamName) {
		d, err := cmd.LocalDate(clientapi.SubmittedOnDateParamName)
		if err != nil {
			return err
		}
		submittedOnDate = d
		b = b.Reset().Parameter(clientapi.SubmittedOnDateParamName).Value(d).NotNull()
	}

	if cmd.HasParameter(clientapi.DateOfBirthParamName) {
		dateOfBirth, err := cmd.LocalDate(clientapi.DateOfBirthParamName)
		if err != nil {
			return err
		}
		today := businessLocalDate()
		b = b.Reset().Parameter(clientapi.DateOfBirthParamName).Value(dateOfBirth).NotNull().
			ValidateDateBefore(&today).ValidateDateBefore(submittedOnDate)
	}
	if cmd.HasParameter(clientapi.GenderIDParamName) {
		genderID := cmd.ExtractIntegerSansLocale(clientapi.GenderIDParamName)
		b = b.Reset().Parameter(clientapi.GenderIDParamName).Value(genderID).IntegerGreaterThanZero()
	}
	if cmd.HasParameter(clientapi.ClientTypeIDParamName) {
		clientType := cmd.ExtractIntegerSansLocale(clientapi.ClientTypeIDParamName)
		b = b.Reset().Parameter(clientapi.ClientTypeIDParamName).Value(clientType).IntegerGreaterThanZero()
	}
	if cmd.HasParameter(clientapi.ClientClassificationIDParamName) {
		clientClassification := cmd.ExtractIntegerSansLocale(clientapi.ClientClassificationIDParamName)
		b = b.Reset().Parameter(clientapi.ClientClassificationIDParamName).Value(clientClassification).IntegerGreaterThanZero()
	}
	if cmd.HasParameter(clientapi.DateFormatParamName) {
		dateFormat := cmd.ExtractString(clientapi.DateFormatParamName)
		b = b.Reset().Parameter(clientapi.DateFormatParamName).Value(dateFormat).NotBlank().ValidDateTimeFormatPattern()
	}

	legalFormID := cmd.ExtractIntegerSansLocale(clientapi.LegalFormIDParamName)
	b = b.Reset().Parameter(clientapi.LegalFormIDParamName).Value(legalFormID).NotNull().InMinMaxRange(1, 2)

	if cmd.HasParameter(clientapi.IsStaffParamName) {
		isStaffFlag := cmd.ExtractBoolean(clientapi.IsStaffParamName)
		b = b.Reset().Parameter(clientapi.IsStaffParamName).Value(isStaffFlag).NotNull()
	}

	v.validateDateFormatWhenPresent(cmd, &b)

	// ClientNonPerson details validation (validateForCreate translates getDataValidationErrorsForCreateOnClientNonPerson).
	if cmd.HasParameter(clientapi.ClientNonPersonDetailsParamName) {
		if hasNested(cmd, clientapi.ClientNonPersonDetailsParamName, clientapi.IncorpNumberParamName) {
			incorpNumber := nestedString(cmd, clientapi.ClientNonPersonDetailsParamName, clientapi.IncorpNumberParamName)
			b = b.Reset().Parameter(clientapi.IncorpNumberParamName).Value(incorpNumber).IgnoreIfNull().NotExceedingLengthOf(50)
		}
		if hasNested(cmd, clientapi.ClientNonPersonDetailsParamName, clientapi.RemarksParamName) {
			remarks := nestedString(cmd, clientapi.ClientNonPersonDetailsParamName, clientapi.RemarksParamName)
			b = b.Reset().Parameter(clientapi.RemarksParamName).Value(remarks).IgnoreIfNull().NotExceedingLengthOf(150)
		}
		if hasNested(cmd, clientapi.ClientNonPersonDetailsParamName, clientapi.ConstitutionIDParamName) {
			raw, _ := cmd.Value[clientapi.ClientNonPersonDetailsParamName].(map[string]any)
			constitution, ok := raw[clientapi.ConstitutionIDParamName].(float64)
			if ok {
				i := int(constitution)
				b = b.Reset().Parameter(clientapi.ConstitutionIDParamName).Value(&i).IntegerGreaterThanZero().NotBlank()
			}
		}
		if hasNested(cmd, clientapi.ClientNonPersonDetailsParamName, clientapi.MainBusinessLineIDParamName) {
			raw, _ := cmd.Value[clientapi.ClientNonPersonDetailsParamName].(map[string]any)
			if v, ok := raw[clientapi.MainBusinessLineIDParamName].(float64); ok {
				i := int(v)
				b = b.Reset().Parameter(clientapi.MainBusinessLineIDParamName).Value(&i).IntegerGreaterThanZero()
			}
		}
	}

	return v.throwIfErrors(b)
}

// ValidateForUpdate mirrors ClientDataValidator.validateForUpdate.
func (v *ClientDataValidator) ValidateForUpdate(cmd *core.JsonCommand) error {
	if err := v.checkUnsupported(cmd, clientapi.ClientUpdateRequestDataParameters); err != nil {
		return err
	}
	if err := v.checkNestedUnsupported(cmd, clientapi.ClientNonPersonDetailsParamName,
		clientapi.ClientNonPersonUpdateRequestDataParameters); err != nil {
		return err
	}

	b := core.NewDataValidatorBuilder(nil).Resource(clientapi.ClientResourceName)
	atLeastOne := false

	if cmd.HasParameter(clientapi.AccountNoParamName) {
		atLeastOne = true
		accountNo := cmd.ExtractString(clientapi.AccountNoParamName)
		b = b.Reset().Parameter(clientapi.AccountNoParamName).Value(accountNo).NotBlank().NotExceedingLengthOf(20)
	}

	if isFullnameProvided(cmd) || isIndividualNameProvided(cmd) {
		if isFullnameProvided(cmd) && !isIndividualNameProvided(cmd) {
			v.fullnameCannotBeBlank(cmd, &b)
		}
		if isIndividualNameProvided(cmd) && !isFullnameProvided(cmd) {
			v.validateRequiredIndividualNamePartsExist(cmd, &b)
		}
		if isFullnameProvided(cmd) && isIndividualNameProvided(cmd) {
			v.validateIndividualNamePartsCannotBeUsedWithFullname(cmd, &b)
		}
	} else if isFullnameParameterPassed(cmd) || isIndividualNamePartParameterPassed(cmd) {
		if isFullnameParameterPassed(cmd) && !isIndividualNamePartParameterPassed(cmd) {
			v.fullnameCannotBeBlank(cmd, &b)
		}
		if isIndividualNamePartParameterPassed(cmd) && !isFullnameParameterPassed(cmd) {
			v.validateRequiredIndividualNamePartsExist(cmd, &b)
		}
		if isFullnameParameterPassed(cmd) && isIndividualNamePartParameterPassed(cmd) {
			b = b.Reset().Parameter(clientapi.IDParamName)
			b.FailWithCode(".no.name.details.passed")
		}
	}

	if cmd.HasParameter(clientapi.FullnameParamName) || cmd.HasParameter(clientapi.LastnameParamName) ||
		cmd.HasParameter(clientapi.MiddlenameParamName) || cmd.HasParameter(clientapi.FirstnameParamName) {
		atLeastOne = true
	}
	if cmd.HasParameter(clientapi.ExternalIDParamName) {
		atLeastOne = true
		externalID := cmd.ExtractString(clientapi.ExternalIDParamName)
		b = b.Reset().Parameter(clientapi.ExternalIDParamName).Value(externalID).NotExceedingLengthOf(100)
	}
	if cmd.HasParameter(clientapi.MobileNoParamName) {
		atLeastOne = true
		mobileNo := cmd.ExtractString(clientapi.MobileNoParamName)
		b = b.Reset().Parameter(clientapi.MobileNoParamName).Value(mobileNo).IgnoreIfNull().
			MatchesRegularExpression(v.PhoneRegex).NotExceedingLengthOf(50)
	}
	if active := cmd.ExtractBoolean(clientapi.ActiveParamName); active != nil {
		atLeastOne = true
		if *active {
			joinedDate, err := cmd.LocalDate(clientapi.ActivationDateParamName)
			if err != nil {
				return err
			}
			b = b.Reset().Parameter(clientapi.ActivationDateParamName).Value(joinedDate).NotNull()
		}
	}
	if cmd.HasParameter(clientapi.StaffIDParamName) {
		atLeastOne = true
		staffID := cmd.ExtractLong(clientapi.StaffIDParamName)
		b = b.Reset().Parameter(clientapi.StaffIDParamName).Value(staffID).IgnoreIfNull().LongGreaterThanZero()
	}
	if cmd.HasParameter(clientapi.SavingsProductIDParamName) {
		atLeastOne = true
		savingsProductID := cmd.ExtractLong(clientapi.SavingsProductIDParamName)
		b = b.Reset().Parameter(clientapi.SavingsProductIDParamName).Value(savingsProductID).IgnoreIfNull().LongGreaterThanZero()
	}
	if cmd.HasParameter(clientapi.GenderIDParamName) {
		atLeastOne = true
		genderID := cmd.ExtractIntegerSansLocale(clientapi.GenderIDParamName)
		b = b.Reset().Parameter(clientapi.GenderIDParamName).Value(genderID).IntegerGreaterThanZero()
	}
	if cmd.HasParameter(clientapi.ClientTypeIDParamName) {
		atLeastOne = true
		clientType := cmd.ExtractIntegerSansLocale(clientapi.ClientTypeIDParamName)
		b = b.Reset().Parameter(clientapi.ClientTypeIDParamName).Value(clientType).IntegerGreaterThanZero()
	}
	if cmd.HasParameter(clientapi.ClientClassificationIDParamName) {
		atLeastOne = true
		clientClassification := cmd.ExtractIntegerSansLocale(clientapi.ClientClassificationIDParamName)
		b = b.Reset().Parameter(clientapi.ClientClassificationIDParamName).Value(clientClassification).IntegerGreaterThanZero()
	}
	var submittedDate *time.Time
	if cmd.HasParameter(clientapi.SubmittedOnDateParamName) {
		atLeastOne = true
		d, err := cmd.LocalDate(clientapi.SubmittedOnDateParamName)
		if err != nil {
			return err
		}
		submittedDate = d
		b = b.Reset().Parameter(clientapi.SubmittedOnDateParamName).Value(d).NotNull()
	}
	if cmd.HasParameter(clientapi.DateOfBirthParamName) {
		atLeastOne = true
		dateOfBirth, err := cmd.LocalDate(clientapi.DateOfBirthParamName)
		if err != nil {
			return err
		}
		today := businessLocalDate()
		b = b.Reset().Parameter(clientapi.DateOfBirthParamName).Value(dateOfBirth).NotNull().
			ValidateDateBefore(&today).ValidateDateBefore(submittedDate)
	}
	if cmd.HasParameter(clientapi.DateFormatParamName) {
		dateFormat := cmd.ExtractString(clientapi.DateFormatParamName)
		b = b.Reset().Parameter(clientapi.DateFormatParamName).Value(dateFormat).NotBlank().ValidDateTimeFormatPattern()
	}
	if cmd.HasParameter(clientapi.LegalFormIDParamName) {
		atLeastOne = true
		legalFormID := cmd.ExtractIntegerSansLocale(clientapi.LegalFormIDParamName)
		b = b.Reset().Parameter(clientapi.LegalFormIDParamName).Value(legalFormID).NotNull().InMinMaxRange(1, 2)
	}
	if cmd.HasParameter(clientapi.IsStaffParamName) {
		isStaffFlag := cmd.ExtractBoolean(clientapi.IsStaffParamName)
		b = b.Reset().Parameter(clientapi.IsStaffParamName).Value(isStaffFlag).NotNull()
	}

	v.validateDateFormatWhenPresent(cmd, &b)

	nonPersonChanged := v.validateUpdateClientNonPerson(cmd, &b)
	if !atLeastOne && !nonPersonChanged {
		b = b.Reset()
		b.AnyOfNotNull(nil)
	}

	return v.throwIfErrors(b)
}

func (v *ClientDataValidator) validateUpdateClientNonPerson(cmd *core.JsonCommand, b **core.DataValidatorBuilder) bool {
	changed := false
	if !cmd.HasParameter(clientapi.ClientNonPersonDetailsParamName) {
		return false
	}
	if hasNested(cmd, clientapi.ClientNonPersonDetailsParamName, clientapi.IncorpNumberParamName) {
		changed = true
		incorpNo := nestedString(cmd, clientapi.ClientNonPersonDetailsParamName, clientapi.IncorpNumberParamName)
		*b = (*b).Reset().Parameter(clientapi.IncorpNumberParamName).Value(incorpNo).IgnoreIfNull().NotExceedingLengthOf(50)
	}
	if hasNested(cmd, clientapi.ClientNonPersonDetailsParamName, clientapi.RemarksParamName) {
		changed = true
		remarks := nestedString(cmd, clientapi.ClientNonPersonDetailsParamName, clientapi.RemarksParamName)
		*b = (*b).Reset().Parameter(clientapi.RemarksParamName).Value(remarks).NotExceedingLengthOf(150)
	}
	return changed
}

// ValidateActivation mirrors ClientDataValidator.validateActivation.
func (v *ClientDataValidator) ValidateActivation(cmd *core.JsonCommand) error {
	if err := v.checkUnsupported(cmd, clientapi.ActivationRequestDataParameters); err != nil {
		return err
	}
	b := core.NewDataValidatorBuilder(nil).Resource(clientapi.ClientResourceName)
	activationDate, err := cmd.LocalDate(clientapi.ActivationDateParamName)
	if err != nil {
		return err
	}
	b = b.Reset().Parameter(clientapi.ActivationDateParamName).Value(activationDate).NotNull()
	return v.throwIfErrors(b)
}

// ValidateClose mirrors ClientDataValidator.validateClose.
func (v *ClientDataValidator) ValidateClose(cmd *core.JsonCommand) error {
	if err := v.checkUnsupported(cmd, clientapi.ClientCloseRequestDataParameters); err != nil {
		return err
	}
	b := core.NewDataValidatorBuilder(nil).Resource(clientapi.ClientResourceName)
	closureDate, err := cmd.LocalDate(clientapi.ClosureDateParamName)
	if err != nil {
		return err
	}
	b = b.Reset().Parameter(clientapi.ClosureDateParamName).Value(closureDate).NotNull()
	closureReasonID := cmd.ExtractLong(clientapi.ClosureReasonIDParamName)
	b = b.Reset().Parameter(clientapi.ClosureReasonIDParamName).Value(closureReasonID).NotNull().LongGreaterThanZero()
	return v.throwIfErrors(b)
}

// ValidateRejection mirrors ClientDataValidator.validateRejection.
func (v *ClientDataValidator) ValidateRejection(cmd *core.JsonCommand) error {
	if err := v.checkUnsupported(cmd, clientapi.ClientRejectDataParameters); err != nil {
		return err
	}
	b := core.NewDataValidatorBuilder(nil).Resource(clientapi.ClientResourceName)
	rejectionDate, err := cmd.LocalDate(clientapi.RejectionDateParamName)
	if err != nil {
		return err
	}
	b = b.Reset().Parameter(clientapi.RejectionDateParamName).Value(rejectionDate).NotNull()
	rejectionReasonID := cmd.ExtractLong(clientapi.RejectionReasonIDParamName)
	b = b.Reset().Parameter(clientapi.RejectionReasonIDParamName).Value(rejectionReasonID).NotNull().LongGreaterThanZero()
	return v.throwIfErrors(b)
}

// ValidateWithdrawn mirrors ClientDataValidator.validateWithdrawn.
func (v *ClientDataValidator) ValidateWithdrawn(cmd *core.JsonCommand) error {
	if err := v.checkUnsupported(cmd, clientapi.ClientWithdrawDataParameters); err != nil {
		return err
	}
	b := core.NewDataValidatorBuilder(nil).Resource(clientapi.ClientResourceName)
	withdrawalDate, err := cmd.LocalDate(clientapi.WithdrawalDateParamName)
	if err != nil {
		return err
	}
	b = b.Reset().Parameter(clientapi.WithdrawalDateParamName).Value(withdrawalDate).NotNull()
	withdrawalReasonID := cmd.ExtractLong(clientapi.WithdrawalReasonIDParamName)
	b = b.Reset().Parameter(clientapi.WithdrawalReasonIDParamName).Value(withdrawalReasonID).NotNull().LongGreaterThanZero()
	return v.throwIfErrors(b)
}

// ValidateReactivate mirrors ClientDataValidator.validateReactivate.
func (v *ClientDataValidator) ValidateReactivate(cmd *core.JsonCommand) error {
	if err := v.checkUnsupported(cmd, clientapi.ReactivationRequestDataParameters); err != nil {
		return err
	}
	b := core.NewDataValidatorBuilder(nil).Resource(clientapi.ClientResourceName)
	reactivationDate, err := cmd.LocalDate(clientapi.ReactivationDateParamName)
	if err != nil {
		return err
	}
	b = b.Reset().Parameter(clientapi.ReactivationDateParamName).Value(reactivationDate).NotNull()
	return v.throwIfErrors(b)
}

// ValidateUndoRejection mirrors ClientDataValidator.validateUndoRejection.
func (v *ClientDataValidator) ValidateUndoRejection(cmd *core.JsonCommand) error {
	if err := v.checkUnsupported(cmd, clientapi.UndoRejectionRequestDataParameters); err != nil {
		return err
	}
	b := core.NewDataValidatorBuilder(nil).Resource(clientapi.ClientResourceName)
	date, err := cmd.LocalDate(clientapi.ReopenedDateParamName)
	if err != nil {
		return err
	}
	today := businessLocalDate()
	b = b.Reset().Parameter(clientapi.ReopenedDateParamName).Value(date).NotNull().ValidateDateBeforeOrEqual(&today)
	return v.throwIfErrors(b)
}

// ValidateUndoWithdrawn mirrors ClientDataValidator.validateUndoWithDrawn.
func (v *ClientDataValidator) ValidateUndoWithdrawn(cmd *core.JsonCommand) error {
	if err := v.checkUnsupported(cmd, clientapi.UndoWithdrawnRequestDataParameters); err != nil {
		return err
	}
	b := core.NewDataValidatorBuilder(nil).Resource(clientapi.ClientResourceName)
	date, err := cmd.LocalDate(clientapi.ReopenedDateParamName)
	if err != nil {
		return err
	}
	today := businessLocalDate()
	b = b.Reset().Parameter(clientapi.ReopenedDateParamName).Value(date).NotNull().ValidateDateBeforeOrEqual(&today)
	return v.throwIfErrors(b)
}

// ValidateAssignStaff mirrors ClientDataValidator.validateForAssignStaff.
func (v *ClientDataValidator) ValidateAssignStaff(cmd *core.JsonCommand) error {
	if err := v.checkUnsupported(cmd, clientapi.AssignStaffRequestDataParameters); err != nil {
		return err
	}
	b := core.NewDataValidatorBuilder(nil).Resource(clientapi.ClientResourceName)
	staffID := cmd.ExtractLong(clientapi.StaffIDParamName)
	b = b.Reset().Parameter(clientapi.StaffIDParamName).Value(staffID).NotNull().LongGreaterThanZero()
	return v.throwIfErrors(b)
}

// ValidateUnassignStaff mirrors ClientDataValidator.validateForUnassignStaff.
func (v *ClientDataValidator) ValidateUnassignStaff(cmd *core.JsonCommand) error {
	return v.ValidateAssignStaff(cmd)
}

func (v *ClientDataValidator) validateDateFormatWhenPresent(cmd *core.JsonCommand, b **core.DataValidatorBuilder) {
	if !cmd.HasParameter(clientapi.DateFormatParamName) {
		return
	}
	dateFormat := cmd.ExtractString(clientapi.DateFormatParamName)
	if dateFormat == "" {
		return
	}
	if !core.ValidJavaDateFormatPattern(dateFormat) {
		message := "Invalid dateFormat: `" + dateFormat + "`. Use a valid Java date/time pattern (e.g. dd MMMM yyyy)."
		*b = (*b).Reset().Parameter(clientapi.DateFormatParamName)
		(*b).FailWithExactCodeAndMessage("validation.msg.invalid.dateFormat.format", message)
	}
}

// ValidateClient mirrors ClientDataValidator.validateClient.
func (v *ClientDataValidator) ValidateClient(fullname, firstname, middlename, lastname string,
	submittedOnDate, activationDate, reopenedDate *time.Time, office *officedomain.Office) error {
	b := core.NewDataValidatorBuilder(nil).Resource(clientapi.ClientResourceName)
	v.validateNameParts(fullname, firstname, middlename, lastname, &b)
	v.validateActivationDate(submittedOnDate, activationDate, reopenedDate, office, b)
	return v.throwIfErrors(b)
}

// ValidateUpdate mirrors ClientDataValidator.validateUpdate.
func (v *ClientDataValidator) ValidateUpdate(submittedOnDate, activationDate, reopenedDate *time.Time,
	office *officedomain.Office) error {
	b := core.NewDataValidatorBuilder(nil).Resource(clientapi.ClientResourceName)
	v.validateActivationDate(submittedOnDate, activationDate, reopenedDate, office, b)
	return v.throwIfErrors(b)
}

// ValidateClientNonPerson mirrors ClientDataValidator.validateClientNonPerson.
func (v *ClientDataValidator) ValidateClientNonPerson(dateOfBirth, incorpValidityTill *time.Time, constitutionID *int64) error {
	b := core.NewDataValidatorBuilder(nil).Resource(clientapi.ClientResourceName)
	v.validateClientNonPersonDates(dateOfBirth, incorpValidityTill, &b)
	if constitutionID == nil {
		b = b.Reset().Parameter(clientapi.ConstitutionIDParamName)
		b.FailWithExactCodeAndMessage("error.msg.clients.constitutionid.is.null", "Constitution ID may not be null")
	}
	return v.throwIfErrors(b)
}

// ValidateClientNonPersonDates mirrors ClientDataValidator.validateClientNonPersonDates.
func (v *ClientDataValidator) ValidateClientNonPersonDates(dateOfBirth, incorpValidityTill *time.Time) error {
	b := core.NewDataValidatorBuilder(nil).Resource(clientapi.ClientResourceName)
	v.validateClientNonPersonDates(dateOfBirth, incorpValidityTill, &b)
	return v.throwIfErrors(b)
}

func (v *ClientDataValidator) validateClientNonPersonDates(dateOfBirth, incorpValidityTill *time.Time, b **core.DataValidatorBuilder) {
	if incorpValidityTill != nil && dateOfBirth != nil && dateOfBirth.After(*incorpValidityTill) {
		*b = (*b).Reset().Parameter(clientapi.IncorpValidityTillParamName)
		(*b).FailWithExactCodeAndMessage("error.msg.clients.incorpValidityTill.after.incorp.date",
			"The incorporation validity date cannot be before the incorporation date.", incorpValidityTill)
	}
}

func (v *ClientDataValidator) validateNameParts(fullname, firstname, middlename, lastname string, b **core.DataValidatorBuilder) {
	if fullname != "" {
		*b = (*b).Reset().Parameter(clientapi.FirstnameParamName).Value(firstname).
			MustBeBlankWhenParameterProvided(clientapi.FullnameParamName, fullname)
		*b = (*b).Reset().Parameter(clientapi.MiddlenameParamName).Value(middlename).
			MustBeBlankWhenParameterProvided(clientapi.FullnameParamName, fullname)
		*b = (*b).Reset().Parameter(clientapi.LastnameParamName).Value(lastname).
			MustBeBlankWhenParameterProvided(clientapi.FullnameParamName, fullname)
	} else {
		*b = (*b).Reset().Parameter(clientapi.FirstnameParamName).Value(firstname).NotBlank().NotExceedingLengthOf(50)
		*b = (*b).Reset().Parameter(clientapi.MiddlenameParamName).Value(middlename).IgnoreIfNull().NotExceedingLengthOf(50)
		*b = (*b).Reset().Parameter(clientapi.LastnameParamName).Value(lastname).NotBlank().NotExceedingLengthOf(50)
	}
}

func (v *ClientDataValidator) validateActivationDate(submittedOnDate, activationDate, reopenedDate *time.Time,
	office *officedomain.Office, b *core.DataValidatorBuilder) {
	today := businessLocalDate()
	if submittedOnDate != nil && submittedOnDate.After(today) {
		b.DataValidationErrors = append(b.DataValidationErrors, core.ParameterError("error.msg.clients.submittedOnDate.in.the.future",
			"submitted date cannot be in the future.", clientapi.SubmittedOnDateParamName, submittedOnDate))
	}
	if activationDate != nil && submittedOnDate != nil && submittedOnDate.After(*activationDate) {
		b.DataValidationErrors = append(b.DataValidationErrors, core.ParameterError("error.msg.clients.submittedOnDate.after.activation.date",
			"submitted date cannot be after the activation date", clientapi.SubmittedOnDateParamName, submittedOnDate))
	}
	if activationDate != nil && reopenedDate != nil && reopenedDate.After(*activationDate) {
		b.DataValidationErrors = append(b.DataValidationErrors, core.ParameterError("error.msg.clients.submittedOnDate.after.reopened.date",
			"reopened date cannot be after the submittedon date", clientapi.ReopenedDateParamName, reopenedDate))
	}
	if activationDate != nil && activationDate.After(today) {
		b.DataValidationErrors = append(b.DataValidationErrors, core.ParameterError("error.msg.clients.activationDate.in.the.future",
			"Activation date cannot be in the future.", clientapi.ActivationDateParamName, activationDate))
	}
	if activationDate != nil && office != nil && office.OpeningDate.After(*activationDate) {
		b.DataValidationErrors = append(b.DataValidationErrors, core.ParameterError("error.msg.clients.activationDate.cannot.be.before.office.activation.date",
			"Client activation date cannot be a date before the office opening date.",
			clientapi.ActivationDateParamName, activationDate))
	}
}

func (v *ClientDataValidator) validateRequiredIndividualNamePartsExist(cmd *core.JsonCommand, b **core.DataValidatorBuilder) {
	firstname := cmd.ExtractString(clientapi.FirstnameParamName)
	*b = (*b).Reset().Parameter(clientapi.FirstnameParamName).Value(firstname).NotBlank().NotExceedingLengthOf(50)
	middlename := cmd.ExtractString(clientapi.MiddlenameParamName)
	*b = (*b).Reset().Parameter(clientapi.MiddlenameParamName).Value(middlename).IgnoreIfNull().NotExceedingLengthOf(50)
	lastname := cmd.ExtractString(clientapi.LastnameParamName)
	*b = (*b).Reset().Parameter(clientapi.LastnameParamName).Value(lastname).NotBlank().NotExceedingLengthOf(50)
}

func (v *ClientDataValidator) fullnameCannotBeBlank(cmd *core.JsonCommand, b **core.DataValidatorBuilder) {
	fullname := cmd.ExtractString(clientapi.FullnameParamName)
	*b = (*b).Reset().Parameter(clientapi.FullnameParamName).Value(fullname).NotBlank().NotExceedingLengthOf(160)
}

func (v *ClientDataValidator) validateIndividualNamePartsCannotBeUsedWithFullname(cmd *core.JsonCommand, b **core.DataValidatorBuilder) {
	firstname := cmd.ExtractString(clientapi.FirstnameParamName)
	if firstname != "" {
		fullname := cmd.ExtractString(clientapi.FullnameParamName)
		*b = (*b).Reset().Parameter(clientapi.FullnameParamName).Value(fullname).
			MustBeBlankWhenParameterProvided(clientapi.FirstnameParamName, firstname)
	}
	middlename := cmd.ExtractString(clientapi.MiddlenameParamName)
	if middlename != "" {
		fullname := cmd.ExtractString(clientapi.FullnameParamName)
		*b = (*b).Reset().Parameter(clientapi.FullnameParamName).Value(fullname).
			MustBeBlankWhenParameterProvided(clientapi.MiddlenameParamName, middlename)
	}
	lastname := cmd.ExtractString(clientapi.LastnameParamName)
	if lastname != "" {
		fullname := cmd.ExtractString(clientapi.FullnameParamName)
		*b = (*b).Reset().Parameter(clientapi.FullnameParamName).Value(fullname).
			MustBeBlankWhenParameterProvided(clientapi.LastnameParamName, lastname)
	}
}

func isIndividualNamePartParameterPassed(cmd *core.JsonCommand) bool {
	return cmd.HasParameter(clientapi.FirstnameParamName) || cmd.HasParameter(clientapi.MiddlenameParamName) ||
		cmd.HasParameter(clientapi.LastnameParamName)
}

func isFullnameParameterPassed(cmd *core.JsonCommand) bool {
	return cmd.HasParameter(clientapi.FullnameParamName)
}

func isIndividualNameProvided(cmd *core.JsonCommand) bool {
	return cmd.ExtractString(clientapi.FirstnameParamName) != "" ||
		cmd.ExtractString(clientapi.MiddlenameParamName) != "" ||
		cmd.ExtractString(clientapi.LastnameParamName) != ""
}

func isFullnameProvided(cmd *core.JsonCommand) bool {
	return cmd.ExtractString(clientapi.FullnameParamName) != ""
}
