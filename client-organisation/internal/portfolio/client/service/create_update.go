package service

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	officeservice "github.com/jbkolaka/fineract-go/client-organisation/internal/organisation/office/service"
	clientapi "github.com/jbkolaka/fineract-go/client-organisation/pkg/portfolio/client/api"
	clientdata "github.com/jbkolaka/fineract-go/client-organisation/internal/portfolio/client/data"
	clientdomain "github.com/jbkolaka/fineract-go/client-organisation/internal/portfolio/client/domain"
	"github.com/jbkolaka/fineract-go/client-organisation/internal/store/postgres"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
)

// ClientService mirrors ClientCreateUpdateWritePlatformService,
// ClientLifecycleWritePlatformService, ClientReadPlatformServiceImpl and
// ClientAssignmentWritePlatformService.
type ClientService struct {
	store         *postgres.Store
	officeService *officeservice.OfficeService
	validator     *clientdata.ClientDataValidator
}

func NewClientService(store *postgres.Store, officeSvc *officeservice.OfficeService) *ClientService {
	return &ClientService{
		store:         store,
		officeService: officeSvc,
		validator:     clientdata.NewClientDataValidator(),
	}
}

func currentUserID(user *security.AuthenticatedUser) *int64 {
	if user == nil || user.Data.UserID == 0 {
		return nil
	}
	id := user.Data.UserID
	return &id
}

func (s *ClientService) updateClientRow(ctx context.Context, q *postgres.Queries, c *clientdomain.Client) error {
	return q.UpdateClient(ctx, postgres.UpdateClientParams{
		ID:                       c.ID,
		AccountNo:                c.AccountNumber,
		ExternalID:               pgText(c.ExternalID.GetValue()),
		StatusEnum:               int32(c.Status),
		ActivationDate:           pgDatePtr(c.ActivationDate),
		OfficeJoiningDate:        pgDatePtr(c.OfficeJoiningDate),
		Firstname:                pgText(c.Firstname),
		Middlename:               pgText(c.Middlename),
		Lastname:                 pgText(c.Lastname),
		Fullname:                 pgText(c.Fullname),
		DisplayName:              c.DisplayName,
		MobileNo:                 pgText(c.MobileNo),
		EmailAddress:             pgText(c.EmailAddress),
		IsStaff:                  c.IsStaff,
		GenderCvID:               pgInt4(c.GenderID),
		DateOfBirth:              pgDatePtr(c.DateOfBirth),
		SubmittedonDate:          pgDatePtr(c.SubmittedOnDate),
		DefaultSavingsProduct:    pgInt8(c.DefaultSavingsProduct),
		ClientTypeCvID:           pgInt4(c.ClientTypeID),
		ClientClassificationCvID: pgInt4(c.ClientClassificationID),
		LegalFormEnum:            pgInt4FromInt(c.LegalForm),
		StaffID:                  pgInt8(c.StaffID),
		ClosedonDate:             pgDatePtr(c.ClosureDate),
		ClosedonUserid:           pgInt8(c.ClosedBy),
		ClosureReasonCvID:        pgInt4(c.ClosureReasonID),
		RejectedonDate:           pgDatePtr(c.RejectionDate),
		RejectedonUserid:         pgInt8(c.RejectedBy),
		RejectReasonCvID:         pgInt4(c.RejectionReasonID),
		WithdrawnOnDate:          pgDatePtr(c.WithdrawalDate),
		WithdrawOnUserid:         pgInt8(c.WithdrawnBy),
		WithdrawReasonCvID:       pgInt4(c.WithdrawalReasonID),
		ReactivatedOnDate:        pgDatePtr(c.ReactivateDate),
		ReactivatedOnUserid:      pgInt8(c.ReactivatedBy),
		ReopenedOnDate:           pgDatePtr(c.ReopenedDate),
		ReopenedByUserid:         pgInt8(c.ReopenedBy),
		UpdatedOn:                pgtype.Date{},
		UpdatedBy:                pgtype.Int8{},
	})
}

// CreateClient mirrors ClientCreateUpdateWritePlatformService.createClient.
func (s *ClientService) CreateClient(ctx context.Context, user *security.AuthenticatedUser, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasPermissionTo("CREATE_CLIENT"); err != nil {
		return nil, err
	}
	if err := s.validator.ValidateForCreate(cmd); err != nil {
		return nil, err
	}

	tx, err := s.store.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.store.Query.WithTx(tx)

	officeID := cmd.ExtractLong(clientapi.OfficeIDParamName)
	if officeID == nil {
		return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.client.officeId.cannot.be.blank", "The parameter `officeId` is mandatory.", "officeId"),
		}}
	}
	clientOffice, err := s.loadOffice(ctx, q, *officeID)
	if err != nil {
		return nil, err
	}

	groupID := cmd.ExtractLong(clientapi.GroupIDParamName)
	if groupID != nil {
		return nil, &core.ResourceNotFoundException{
			GlobalisationMessageCode: "error.msg.group.id.invalid",
			DefaultUserMessage:       "Group with identifier " + int64String(*groupID) + " does not exist",
			Args:                     []any{*groupID},
		}
	}

	staffID := cmd.ExtractLong(clientapi.StaffIDParamName)
	if staffID != nil {
		if err := validateStaffForOfficeHierarchy(ctx, q, *staffID, clientOffice.Hierarchy); err != nil {
			return nil, err
		}
	}

	genderID := cmd.ExtractLong(clientapi.GenderIDParamName)
	if genderID != nil {
		if err := validateCodeValue(ctx, q, clientapi.Gender, *genderID); err != nil {
			return nil, err
		}
	}
	clientTypeID := cmd.ExtractLong(clientapi.ClientTypeIDParamName)
	if clientTypeID != nil {
		if err := validateCodeValue(ctx, q, clientapi.ClientType, *clientTypeID); err != nil {
			return nil, err
		}
	}
	clientClassificationID := cmd.ExtractLong(clientapi.ClientClassificationIDParamName)
	if clientClassificationID != nil {
		if err := validateCodeValue(ctx, q, clientapi.ClientClassification, *clientClassificationID); err != nil {
			return nil, err
		}
	}

	legalFormParam := cmd.ExtractIntegerSansLocale(clientapi.LegalFormIDParamName)
	legalForm := clientdomain.LegalFormFromInt(legalFormParam)
	if legalForm == nil {
		person := clientdomain.LegalFormPerson
		legalForm = &person
	}
	isEntity := legalForm.IsEntity()
	legalFormValue := legalForm.Value()

	accountNo := cmd.ExtractString(clientapi.AccountNoParamName)
	mobileNo := cmd.ExtractString(clientapi.MobileNoParamName)
	emailAddress := cmd.ExtractString(clientapi.EmailAddressParamName)
	firstname := cmd.ExtractString(clientapi.FirstnameParamName)
	middlename := cmd.ExtractString(clientapi.MiddlenameParamName)
	lastname := cmd.ExtractString(clientapi.LastnameParamName)
	fullname := cmd.ExtractString(clientapi.FullnameParamName)
	isStaff := cmd.BooleanPrimitiveValueOfParameterNamed(clientapi.IsStaffParamName)

	var dateOfBirth *time.Time
	if cmd.HasParameter(clientapi.DateOfBirthParamName) {
		dateOfBirth, err = cmd.LocalDate(clientapi.DateOfBirthParamName)
		if err != nil {
			return nil, err
		}
	}

	status := clientdomain.StatusPending
	active := false
	if cmd.HasParameter("active") {
		active = cmd.BooleanPrimitiveValueOfParameterNamed(clientapi.ActiveParamName)
	}
	var activationDate, officeJoiningDate *time.Time
	if active {
		status = clientdomain.StatusActive
		activationDate, err = cmd.LocalDate(clientapi.ActivationDateParamName)
		if err != nil {
			return nil, err
		}
		officeJoiningDate = activationDate
	}

	submittedOnDate := businessLocalDate()
	if cmd.HasParameter(clientapi.SubmittedOnDateParamName) {
		d, err := cmd.LocalDate(clientapi.SubmittedOnDateParamName)
		if err != nil {
			return nil, err
		}
		if d != nil {
			submittedOnDate = *d
		}
	}
	if active && activationDate != nil && submittedOnDate.After(*activationDate) {
		submittedOnDate = *activationDate
	}

	externalID := core.ProduceExternalID(cmd.ExtractString(clientapi.ExternalIDParamName))

	newClient := &clientdomain.Client{
		AccountNumber:     accountNo,
		Status:            status.Value(),
		OfficeID:          clientOffice.ID,
		OfficeName:        clientOffice.Name,
		OfficeHierarchy:   clientOffice.Hierarchy,
		StaffID:           staffID,
		ActivationDate:    activationDate,
		OfficeJoiningDate: officeJoiningDate,
		Firstname:         firstname,
		Middlename:        middlename,
		Lastname:          lastname,
		Fullname:          fullname,
		ExternalID:        externalID,
		MobileNo:          mobileNo,
		EmailAddress:      emailAddress,
		IsStaff:           isStaff,
		GenderID:          genderID,
		DateOfBirth:       dateOfBirth,
		SubmittedOnDate:   &submittedOnDate,
		SubmittedOnUserID: currentUserID(user),
		ActivatedBy: func() *int64 {
			if active {
				return currentUserID(user)
			}
			return nil
		}(),
		DefaultSavingsProduct:  cmd.ExtractLong(clientapi.SavingsProductIDParamName),
		ClientTypeID:           clientTypeID,
		ClientClassificationID: clientClassificationID,
		LegalForm:              &legalFormValue,
		OfficeOpeningDate:      &clientOffice.OpeningDate,
	}
	if officeID != nil {
		newClient.OfficeID = *officeID
	}
	newClient.DeriveDisplayName()

	if err := s.validator.ValidateClient(newClient.Fullname, newClient.Firstname, newClient.Middlename, newClient.Lastname,
		newClient.SubmittedOnDate, newClient.ActivationDate, newClient.ReopenedDate, clientOffice); err != nil {
		return nil, err
	}

	accountNoToInsert := accountNo
	if strings.TrimSpace(accountNoToInsert) == "" {
		accountNoToInsert = randomAccountNo(19)
	}
	id, err := q.CreateClient(ctx, postgres.CreateClientParams{
		AccountNo:                accountNoToInsert,
		ExternalID:               pgText(newClient.ExternalID.GetValue()),
		StatusEnum:               int32(newClient.Status),
		ActivationDate:           pgDatePtr(newClient.ActivationDate),
		OfficeJoiningDate:        pgDatePtr(newClient.OfficeJoiningDate),
		OfficeID:                 newClient.OfficeID,
		Firstname:                pgText(newClient.Firstname),
		Middlename:               pgText(newClient.Middlename),
		Lastname:                 pgText(newClient.Lastname),
		Fullname:                 pgText(newClient.Fullname),
		DisplayName:              newClient.DisplayName,
		MobileNo:                 pgText(newClient.MobileNo),
		EmailAddress:             pgText(newClient.EmailAddress),
		IsStaff:                  newClient.IsStaff,
		GenderCvID:               pgInt4(newClient.GenderID),
		DateOfBirth:              pgDatePtr(newClient.DateOfBirth),
		SubmittedonDate:          pgDatePtr(newClient.SubmittedOnDate),
		SubmittedonUserid:        pgInt8(newClient.SubmittedOnUserID),
		ActivatedonUserid:        pgInt8(newClient.ActivatedBy),
		DefaultSavingsProduct:    pgInt8(newClient.DefaultSavingsProduct),
		ClientTypeCvID:           pgInt4(newClient.ClientTypeID),
		ClientClassificationCvID: pgInt4(newClient.ClientClassificationID),
		LegalFormEnum:            pgInt4FromInt(newClient.LegalForm),
	})
	if err != nil {
		return nil, handleClientDataIntegrityIssues(cmd, err)
	}
	newClient.ID = id
	newClient.AccountNumber = accountNoToInsert
	if strings.TrimSpace(accountNo) == "" {
		newClient.AccountNumber = clientdomain.AccountNumberFromID(id)
		if err := q.UpdateClientAccountNo(ctx, postgres.UpdateClientAccountNoParams{
			ID:        id,
			AccountNo: newClient.AccountNumber,
		}); err != nil {
			return nil, err
		}
	}

	if isEntity {
		if err := s.extractAndCreateClientNonPerson(ctx, q, newClient, cmd); err != nil {
			return nil, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	result := &core.CommandProcessingResult{
		OfficeID:   core.Int64Ptr(clientOffice.ID),
		ClientID:   core.Int64Ptr(id),
		ResourceID: core.Int64Ptr(id),
		GroupID:    groupID,
	}
	if !newClient.ExternalID.IsEmpty() {
		result.ResourceExternalID = newClient.ExternalID.GetValue()
	}
	return result, nil
}

// UpdateClient mirrors ClientCreateUpdateWritePlatformService.updateClient.
func (s *ClientService) UpdateClient(ctx context.Context, user *security.AuthenticatedUser, clientID int64, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasUpdatePermission("client"); err != nil {
		return nil, err
	}
	if err := s.validator.ValidateForUpdate(cmd); err != nil {
		return nil, err
	}

	tx, err := s.store.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.store.Query.WithTx(tx)

	client, err := s.findClient(ctx, q, clientID)
	if err != nil {
		return nil, err
	}
	if err := user.ValidateAccessRights(client.OfficeHierarchy); err != nil {
		return nil, err
	}

	changes := map[string]any{}

	if cmd.IsChangeInIntegerParameterNamed(clientapi.StatusParamName, &client.Status) {
		newValue := cmd.ExtractIntegerSansLocale(clientapi.StatusParamName)
		if newValue != nil {
			changes[clientapi.StatusParamName] = clientdata.StatusEnumOption(clientdomain.ClientStatusFromInt(*newValue))
			client.Status = clientdomain.ClientStatusFromInt(*newValue).Value()
		}
	}

	if cmd.IsChangeInStringParameterNamed(clientapi.AccountNoParamName, client.AccountNumber) {
		newValue := cmd.ExtractString(clientapi.AccountNoParamName)
		changes[clientapi.AccountNoParamName] = newValue
		client.AccountNumber = newValue
	}

	externalIDValue := cmd.ExtractString(clientapi.ExternalIDParamName)
	if cmd.IsChangeInStringParameterNamed(clientapi.ExternalIDParamName, client.ExternalID.GetValue()) {
		changes[clientapi.ExternalIDParamName] = externalIDValue
		client.ExternalID = core.ProduceExternalID(externalIDValue)
	}

	if cmd.IsChangeInStringParameterNamed(clientapi.MobileNoParamName, client.MobileNo) {
		newValue := cmd.ExtractString(clientapi.MobileNoParamName)
		changes[clientapi.MobileNoParamName] = newValue
		client.MobileNo = newValue
	}
	if cmd.IsChangeInStringParameterNamed(clientapi.EmailAddressParamName, client.EmailAddress) {
		newValue := cmd.ExtractString(clientapi.EmailAddressParamName)
		changes[clientapi.EmailAddressParamName] = newValue
		client.EmailAddress = newValue
	}
	if cmd.IsChangeInStringParameterNamed(clientapi.FirstnameParamName, client.Firstname) {
		newValue := cmd.ExtractString(clientapi.FirstnameParamName)
		changes[clientapi.FirstnameParamName] = newValue
		client.Firstname = newValue
	}
	if cmd.IsChangeInStringParameterNamed(clientapi.MiddlenameParamName, client.Middlename) {
		newValue := cmd.ExtractString(clientapi.MiddlenameParamName)
		changes[clientapi.MiddlenameParamName] = newValue
		client.Middlename = newValue
	}
	if cmd.IsChangeInStringParameterNamed(clientapi.LastnameParamName, client.Lastname) {
		newValue := cmd.ExtractString(clientapi.LastnameParamName)
		changes[clientapi.LastnameParamName] = newValue
		client.Lastname = newValue
	}
	if cmd.IsChangeInStringParameterNamed(clientapi.FullnameParamName, client.Fullname) {
		newValue := cmd.ExtractString(clientapi.FullnameParamName)
		changes[clientapi.FullnameParamName] = newValue
		client.Fullname = newValue
	}

	if cmd.IsChangeInLongParameterNamed(clientapi.StaffIDParamName, client.StaffID) {
		newValue := cmd.ExtractLong(clientapi.StaffIDParamName)
		changes[clientapi.StaffIDParamName] = newValue
	}
	if cmd.IsChangeInLongParameterNamed(clientapi.GenderIDParamName, client.GenderID) {
		newValue := cmd.ExtractLong(clientapi.GenderIDParamName)
		changes[clientapi.GenderIDParamName] = newValue
	}
	if cmd.IsChangeInLongParameterNamed(clientapi.SavingsProductIDParamName, client.DefaultSavingsProduct) {
		newValue := cmd.ExtractLong(clientapi.SavingsProductIDParamName)
		changes[clientapi.SavingsProductIDParamName] = newValue
	}
	if cmd.IsChangeInLongParameterNamed(clientapi.ClientTypeIDParamName, client.ClientTypeID) {
		newValue := cmd.ExtractLong(clientapi.ClientTypeIDParamName)
		changes[clientapi.ClientTypeIDParamName] = newValue
	}
	if cmd.IsChangeInLongParameterNamed(clientapi.ClientClassificationIDParamName, client.ClientClassificationID) {
		newValue := cmd.ExtractLong(clientapi.ClientClassificationIDParamName)
		changes[clientapi.ClientClassificationIDParamName] = newValue
	}

	legalFormChanged := cmd.IsChangeInIntegerParameterNamed(clientapi.LegalFormIDParamName, client.LegalForm)
	if legalFormChanged {
		newValue := cmd.ExtractIntegerSansLocale(clientapi.LegalFormIDParamName)
		if newValue != nil {
			if lf := clientdomain.LegalFormFromInt(newValue); lf != nil {
				changes[clientapi.LegalFormIDParamName] = clientdata.LegalFormEnumOption(*lf)
				v := lf.Value()
				client.LegalForm = &v
				client.ResetDerivedNames(*lf)
			} else {
				changes[clientapi.LegalFormIDParamName] = nil
				client.LegalForm = nil
			}
		} else {
			changes[clientapi.LegalFormIDParamName] = nil
			client.LegalForm = nil
		}
	}

	dateFormatAsInput := cmd.DateFormat()
	localeAsInput := cmd.Locale()

	if cmd.HasParameter(clientapi.ActivationDateParamName) {
		newDate, err := cmd.LocalDate(clientapi.ActivationDateParamName)
		if err != nil {
			return nil, err
		}
		if !core.SameDate(newDate, client.ActivationDate) {
			changes[clientapi.ActivationDateParamName] = cmd.StringValueOfParameterNamed(clientapi.ActivationDateParamName)
			changes[clientapi.DateFormatParamName] = dateFormatAsInput
			changes[clientapi.LocaleParamName] = localeAsInput
			client.ActivationDate = newDate
			client.OfficeJoiningDate = newDate
		}
	}
	if cmd.HasParameter(clientapi.DateOfBirthParamName) {
		newDate, err := cmd.LocalDate(clientapi.DateOfBirthParamName)
		if err != nil {
			return nil, err
		}
		if !core.SameDate(newDate, client.DateOfBirth) {
			changes[clientapi.DateOfBirthParamName] = cmd.StringValueOfParameterNamed(clientapi.DateOfBirthParamName)
			changes[clientapi.DateFormatParamName] = dateFormatAsInput
			changes[clientapi.LocaleParamName] = localeAsInput
			client.DateOfBirth = newDate
		}
	}
	if cmd.HasParameter(clientapi.SubmittedOnDateParamName) {
		newDate, err := cmd.LocalDate(clientapi.SubmittedOnDateParamName)
		if err != nil {
			return nil, err
		}
		if !core.SameDate(newDate, client.SubmittedOnDate) {
			changes[clientapi.SubmittedOnDateParamName] = cmd.StringValueOfParameterNamed(clientapi.SubmittedOnDateParamName)
			changes[clientapi.DateFormatParamName] = dateFormatAsInput
			changes[clientapi.LocaleParamName] = localeAsInput
			client.SubmittedOnDate = newDate
		}
	}

	office, err := s.loadOffice(ctx, q, client.OfficeID)
	if err != nil {
		return nil, err
	}
	if err := s.validator.ValidateUpdate(client.SubmittedOnDate, client.ActivationDate, client.ReopenedDate, office); err != nil {
		return nil, err
	}

	client.DeriveDisplayName()

	if _, ok := changes[clientapi.StaffIDParamName]; ok {
		newValue := cmd.ExtractLong(clientapi.StaffIDParamName)
		if newValue != nil {
			if err := validateStaffForOfficeHierarchy(ctx, q, *newValue, client.OfficeHierarchy); err != nil {
				return nil, err
			}
		}
		client.StaffID = newValue
	}
	if _, ok := changes[clientapi.GenderIDParamName]; ok {
		newValue := cmd.ExtractLong(clientapi.GenderIDParamName)
		if newValue != nil {
			if err := validateCodeValue(ctx, q, clientapi.Gender, *newValue); err != nil {
				return nil, err
			}
		}
		client.GenderID = newValue
	}
	if _, ok := changes[clientapi.SavingsProductIDParamName]; ok {
		if client.IsActive() {
			return nil, &clientdomain.ClientActiveForUpdateException{
				ClientID:      clientID,
				ParameterName: clientapi.SavingsProductIDParamName,
			}
		}
		client.DefaultSavingsProduct = cmd.ExtractLong(clientapi.SavingsProductIDParamName)
	}
	if _, ok := changes[clientapi.ClientTypeIDParamName]; ok {
		newValue := cmd.ExtractLong(clientapi.ClientTypeIDParamName)
		if newValue != nil {
			if err := validateCodeValue(ctx, q, clientapi.ClientType, *newValue); err != nil {
				return nil, err
			}
		}
		client.ClientTypeID = newValue
	}
	if _, ok := changes[clientapi.ClientClassificationIDParamName]; ok {
		newValue := cmd.ExtractLong(clientapi.ClientClassificationIDParamName)
		if newValue != nil {
			if err := validateCodeValue(ctx, q, clientapi.ClientClassification, *newValue); err != nil {
				return nil, err
			}
		}
		client.ClientClassificationID = newValue
	}

	if len(changes) > 0 {
		if err := s.updateClientRow(ctx, q, client); err != nil {
			return nil, handleClientDataIntegrityIssues(cmd, err)
		}
	}

	if legalFormChanged {
		isChangedToEntity := false
		if client.LegalForm != nil {
			if lf := clientdomain.LegalFormFromInt(client.LegalForm); lf != nil {
				isChangedToEntity = lf.IsEntity()
			}
		}
		existing, getErr := q.GetClientNonPersonByClientID(ctx, clientID)
		hasExisting := getErr == nil
		if getErr != nil && !errors.Is(getErr, pgx.ErrNoRows) {
			return nil, getErr
		}
		if isChangedToEntity {
			if !hasExisting {
				if err := s.extractAndCreateClientNonPerson(ctx, q, client, cmd); err != nil {
					return nil, err
				}
			} else if err := s.updateClientNonPerson(ctx, q, existing, cmd, changes); err != nil {
				return nil, err
			}
		} else if hasExisting {
			if err := q.DeleteClientNonPersonByClientID(ctx, clientID); err != nil {
				return nil, err
			}
		}
	} else if existing, getErr := q.GetClientNonPersonByClientID(ctx, clientID); getErr == nil {
		if err := s.updateClientNonPerson(ctx, q, existing, cmd, changes); err != nil {
			return nil, err
		}
	} else if !errors.Is(getErr, pgx.ErrNoRows) {
		return nil, getErr
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	result := &core.CommandProcessingResult{
		OfficeID:   core.Int64Ptr(client.OfficeID),
		ClientID:   core.Int64Ptr(clientID),
		ResourceID: core.Int64Ptr(clientID),
		Changes:    changes,
	}
	if !client.ExternalID.IsEmpty() {
		result.ResourceExternalID = client.ExternalID.GetValue()
	}
	return result, nil
}

// DeleteClient mirrors ClientCreateUpdateWritePlatformService.deleteClient.
func (s *ClientService) DeleteClient(ctx context.Context, user *security.AuthenticatedUser, clientID int64) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasDeletePermission("client"); err != nil {
		return nil, err
	}
	tx, err := s.store.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.store.Query.WithTx(tx)

	client, err := s.findClient(ctx, q, clientID)
	if err != nil {
		return nil, err
	}
	if client.IsNotPending() {
		return nil, &clientdomain.ClientMustBePendingToBeDeletedException{ClientID: clientID}
	}
	if _, err := q.GetClientNonPersonByClientID(ctx, clientID); err == nil {
		if err := q.DeleteClientNonPersonByClientID(ctx, clientID); err != nil {
			return nil, err
		}
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if err := q.DeleteClient(ctx, clientID); err != nil {
		return nil, handleClientDataIntegrityIssues(nil, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	result := &core.CommandProcessingResult{
		OfficeID:   core.Int64Ptr(client.OfficeID),
		ClientID:   core.Int64Ptr(clientID),
		ResourceID: core.Int64Ptr(clientID),
	}
	if !client.ExternalID.IsEmpty() {
		result.ResourceExternalID = client.ExternalID.GetValue()
	}
	return result, nil
}

// extractAndCreateClientNonPerson mirrors ClientCreateUpdateWritePlatformService.extractAndCreateClientNonPerson.
func (s *ClientService) extractAndCreateClientNonPerson(ctx context.Context, q *postgres.Queries, client *clientdomain.Client, cmd *core.JsonCommand) error {
	raw, ok := cmd.Value[clientapi.ClientNonPersonDetailsParamName]
	if !ok || raw == nil {
		return nil
	}
	nested, ok := raw.(map[string]any)
	if !ok || len(nested) == 0 {
		return nil
	}
	incorpNumber := nestedStringValue(nested, clientapi.IncorpNumberParamName)
	remarks := nestedStringValue(nested, clientapi.RemarksParamName)
	incorpValidityTill, err := nestedDateValue(cmd, nested, clientapi.IncorpValidityTillParamName)
	if err != nil {
		return err
	}
	constitutionID := nestedInt64Value(nested, clientapi.ConstitutionIDParamName)
	if err := s.validator.ValidateClientNonPerson(client.DateOfBirth, incorpValidityTill, constitutionID); err != nil {
		return err
	}
	if constitutionID != nil {
		if err := validateCodeValue(ctx, q, clientapi.ClientNonPersonConstitution, *constitutionID); err != nil {
			return err
		}
	}
	mainBusinessLineID := nestedInt64Value(nested, clientapi.MainBusinessLineIDParamName)
	if mainBusinessLineID != nil {
		if err := validateCodeValue(ctx, q, clientapi.ClientNonPersonMainBusinessLine, *mainBusinessLineID); err != nil {
			return err
		}
	}
	return q.CreateClientNonPerson(ctx, postgres.CreateClientNonPersonParams{
		ClientID:             client.ID,
		ConstitutionCvID:     pgInt4(constitutionID),
		IncorpNo:             pgText(incorpNumber),
		IncorpValidityTill:   pgDatePtr(incorpValidityTill),
		MainBusinessLineCvID: pgInt4(mainBusinessLineID),
		Remarks:              pgText(remarks),
	})
}

// updateClientNonPerson mirrors the update section of ClientCreateUpdateWritePlatformService.updateClient.
func (s *ClientService) updateClientNonPerson(ctx context.Context, q *postgres.Queries, existing postgres.MClientNonPerson, cmd *core.JsonCommand, changes map[string]any) error {
	raw, ok := cmd.Value[clientapi.ClientNonPersonDetailsParamName]
	if !ok || raw == nil {
		return nil
	}
	nested, ok := raw.(map[string]any)
	if !ok {
		return nil
	}
	incorpNumber := textValue(existing.IncorpNo)
	remarks := textValue(existing.Remarks)
	incorpValidityTill := datePtr(existing.IncorpValidityTill)
	constitutionID := int4Ptr(existing.ConstitutionCvID)
	mainBusinessLineID := int4Ptr(existing.MainBusinessLineCvID)

	if _, ok := nested[clientapi.IncorpNumberParamName]; ok {
		newValue := nestedStringValue(nested, clientapi.IncorpNumberParamName)
		if newValue != incorpNumber {
			changes[clientapi.IncorpNumberParamName] = newValue
			incorpNumber = newValue
		}
	}
	if _, ok := nested[clientapi.RemarksParamName]; ok {
		newValue := nestedStringValue(nested, clientapi.RemarksParamName)
		if newValue != remarks {
			changes[clientapi.RemarksParamName] = newValue
			remarks = newValue
		}
	}
	if _, ok := nested[clientapi.IncorpValidityTillParamName]; ok {
		newDate, err := nestedDateValue(cmd, nested, clientapi.IncorpValidityTillParamName)
		if err != nil {
			return err
		}
		if !core.SameDate(newDate, incorpValidityTill) {
			incorpValidityTill = newDate
			changes[clientapi.IncorpValidityTillParamName] = nestedStringValue(nested, clientapi.IncorpValidityTillParamName)
			changes[clientapi.DateFormatParamName] = cmd.DateFormat()
			changes[clientapi.LocaleParamName] = cmd.Locale()
		}
	}
	if _, ok := nested[clientapi.ConstitutionIDParamName]; ok {
		newValue := nestedInt64Value(nested, clientapi.ConstitutionIDParamName)
		if newValue != nil {
			if err := validateCodeValue(ctx, q, clientapi.ClientNonPersonConstitution, *newValue); err != nil {
				return err
			}
		}
		changes[clientapi.ConstitutionIDParamName] = newValue
		constitutionID = newValue
	}
	if _, ok := nested[clientapi.MainBusinessLineIDParamName]; ok {
		newValue := nestedInt64Value(nested, clientapi.MainBusinessLineIDParamName)
		if newValue != nil {
			if err := validateCodeValue(ctx, q, clientapi.ClientNonPersonMainBusinessLine, *newValue); err != nil {
				return err
			}
		}
		changes[clientapi.MainBusinessLineIDParamName] = newValue
		mainBusinessLineID = newValue
	}
	return q.UpdateClientNonPerson(ctx, postgres.UpdateClientNonPersonParams{
		ClientID:             existing.ClientID,
		ConstitutionCvID:     pgInt4(constitutionID),
		IncorpNo:             pgText(incorpNumber),
		IncorpValidityTill:   pgDatePtr(incorpValidityTill),
		MainBusinessLineCvID: pgInt4(mainBusinessLineID),
		Remarks:              pgText(remarks),
	})
}

func int64String(v int64) string {
	return strconv.FormatInt(v, 10)
}

func nestedStringValue(nested map[string]any, key string) string {
	if v, ok := nested[key]; ok {
		if s, ok := v.(string); ok {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

func nestedInt64Value(nested map[string]any, key string) *int64 {
	v, ok := nested[key]
	if !ok || v == nil {
		return nil
	}
	switch x := v.(type) {
	case float64:
		n := int64(x)
		return &n
	case string:
		n, err := strconv.ParseInt(strings.TrimSpace(x), 10, 64)
		if err != nil {
			return nil
		}
		return &n
	}
	return nil
}

func nestedDateValue(cmd *core.JsonCommand, nested map[string]any, key string) (*time.Time, error) {
	raw := nestedStringValue(nested, key)
	if raw == "" {
		return nil, nil
	}
	dateFormat := nestedStringValue(nested, clientapi.DateFormatParamName)
	if dateFormat == "" {
		dateFormat = cmd.DateFormat()
	}
	locale := nestedStringValue(nested, clientapi.LocaleParamName)
	if locale == "" {
		locale = cmd.Locale()
	}
	return core.ParseFineractDate(raw, key, dateFormat, locale)
}
