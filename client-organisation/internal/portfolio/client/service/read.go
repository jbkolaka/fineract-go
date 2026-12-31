package service

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	clientapi "github.com/jbkolaka/fineract-go/client-organisation/pkg/portfolio/client/api"
	clientdata "github.com/jbkolaka/fineract-go/client-organisation/internal/portfolio/client/data"
	clientdomain "github.com/jbkolaka/fineract-go/client-organisation/internal/portfolio/client/domain"
	"github.com/jbkolaka/fineract-go/client-organisation/internal/store/postgres"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
)

// ClientSearchParameters mirrors org.apache.fineract.infrastructure.core.service.SearchParameters
// for the client list endpoint.
type ClientSearchParameters struct {
	OfficeID       *int64
	ExternalID     string
	DisplayName    string
	Firstname      string
	Lastname       string
	Status         string
	UnderHierarchy string
	Offset         *int32
	Limit          *int32
	OrderBy        string
	SortOrder      string
	OrphansOnly    bool
	LegalForm      *int
	StaffID        *int64
}

type clientDetail struct {
	ID                       int64
	AccountNo                string
	ExternalID               pgtype.Text
	StatusEnum               int32
	SubStatus                pgtype.Int4
	ActivationDate           pgtype.Date
	OfficeJoiningDate        pgtype.Date
	OfficeID                 int64
	TransferToOfficeID       pgtype.Int8
	StaffID                  pgtype.Int8
	Firstname                pgtype.Text
	Middlename               pgtype.Text
	Lastname                 pgtype.Text
	Fullname                 pgtype.Text
	DisplayName              string
	MobileNo                 pgtype.Text
	EmailAddress             pgtype.Text
	IsStaff                  bool
	GenderCvID               pgtype.Int4
	DateOfBirth              pgtype.Date
	ImageID                  pgtype.Int8
	ClosureReasonCvID        pgtype.Int4
	ClosedonDate             pgtype.Date
	SubmittedonDate          pgtype.Date
	SubmittedonUserid        pgtype.Int8
	ActivatedonUserid        pgtype.Int8
	ClosedonUserid           pgtype.Int8
	DefaultSavingsProduct    pgtype.Int8
	DefaultSavingsAccount    pgtype.Int8
	ClientTypeCvID           pgtype.Int4
	ClientClassificationCvID pgtype.Int4
	LegalFormEnum            pgtype.Int4
	ReopenedOnDate           pgtype.Date
	OfficeName               string
	OfficeHierarchy          pgtype.Text
	TransferToOfficeName     pgtype.Text
	StaffName                pgtype.Text
	GenderValue              pgtype.Text
	ClientTypeValue          pgtype.Text
	ClassificationValue      pgtype.Text
}

func detailFromGetRow(r postgres.GetClientDetailByIDRow) clientDetail {
	return clientDetail{
		ID: r.ID, AccountNo: r.AccountNo, ExternalID: r.ExternalID, StatusEnum: r.StatusEnum,
		SubStatus: r.SubStatus, ActivationDate: r.ActivationDate, OfficeJoiningDate: r.OfficeJoiningDate,
		OfficeID: r.OfficeID, TransferToOfficeID: r.TransferToOfficeID, StaffID: r.StaffID,
		Firstname: r.Firstname, Middlename: r.Middlename, Lastname: r.Lastname, Fullname: r.Fullname,
		DisplayName: r.DisplayName, MobileNo: r.MobileNo, EmailAddress: r.EmailAddress, IsStaff: r.IsStaff,
		GenderCvID: r.GenderCvID, DateOfBirth: r.DateOfBirth, ImageID: r.ImageID,
		ClosureReasonCvID: r.ClosureReasonCvID, ClosedonDate: r.ClosedonDate,
		SubmittedonDate: r.SubmittedonDate, SubmittedonUserid: r.SubmittedonUserid,
		ActivatedonUserid: r.ActivatedonUserid, ClosedonUserid: r.ClosedonUserid,
		DefaultSavingsProduct: r.DefaultSavingsProduct, DefaultSavingsAccount: r.DefaultSavingsAccount,
		ClientTypeCvID: r.ClientTypeCvID, ClientClassificationCvID: r.ClientClassificationCvID,
		LegalFormEnum: r.LegalFormEnum, ReopenedOnDate: r.ReopenedOnDate,
		OfficeName: r.OfficeName, OfficeHierarchy: r.OfficeHierarchy,
		TransferToOfficeName: r.TransferToOfficeName, StaffName: r.StaffName,
		GenderValue: r.GenderValue, ClientTypeValue: r.ClientTypeValue, ClassificationValue: r.ClassificationValue,
	}
}

func detailFromListRow(r postgres.ListClientDetailsByHierarchyRow) clientDetail {
	return clientDetail{
		ID: r.ID, AccountNo: r.AccountNo, ExternalID: r.ExternalID, StatusEnum: r.StatusEnum,
		SubStatus: r.SubStatus, ActivationDate: r.ActivationDate, OfficeJoiningDate: r.OfficeJoiningDate,
		OfficeID: r.OfficeID, TransferToOfficeID: r.TransferToOfficeID, StaffID: r.StaffID,
		Firstname: r.Firstname, Middlename: r.Middlename, Lastname: r.Lastname, Fullname: r.Fullname,
		DisplayName: r.DisplayName, MobileNo: r.MobileNo, EmailAddress: r.EmailAddress, IsStaff: r.IsStaff,
		GenderCvID: r.GenderCvID, DateOfBirth: r.DateOfBirth, ImageID: r.ImageID,
		ClosureReasonCvID: r.ClosureReasonCvID, ClosedonDate: r.ClosedonDate,
		SubmittedonDate: r.SubmittedonDate, SubmittedonUserid: r.SubmittedonUserid,
		ActivatedonUserid: r.ActivatedonUserid, ClosedonUserid: r.ClosedonUserid,
		DefaultSavingsProduct: r.DefaultSavingsProduct, DefaultSavingsAccount: r.DefaultSavingsAccount,
		ClientTypeCvID: r.ClientTypeCvID, ClientClassificationCvID: r.ClientClassificationCvID,
		LegalFormEnum: r.LegalFormEnum, ReopenedOnDate: r.ReopenedOnDate,
		OfficeName: r.OfficeName, OfficeHierarchy: r.OfficeHierarchy,
		TransferToOfficeName: r.TransferToOfficeName, StaffName: r.StaffName,
		GenderValue: r.GenderValue, ClientTypeValue: r.ClientTypeValue, ClassificationValue: r.ClassificationValue,
	}
}

func clientDataFromDetail(d clientDetail) clientdata.ClientData {
	status := clientdata.StatusEnumOption(clientdomain.ClientStatusFromInt(int(d.StatusEnum)))
	isActive := clientdomain.ClientStatusFromInt(int(d.StatusEnum)).IsActive()
	d2 := clientdata.ClientData{
		ID:                   core.Int64Ptr(d.ID),
		AccountNo:            d.AccountNo,
		ExternalID:           textValue(d.ExternalID),
		Status:               status,
		Active:               &isActive,
		ActivationDate:       datePtr(d.ActivationDate),
		Firstname:            textValue(d.Firstname),
		Middlename:           textValue(d.Middlename),
		Lastname:             textValue(d.Lastname),
		Fullname:             textValue(d.Fullname),
		DisplayName:          d.DisplayName,
		MobileNo:             textValue(d.MobileNo),
		EmailAddress:         textValue(d.EmailAddress),
		DateOfBirth:          datePtr(d.DateOfBirth),
		IsStaff:              &d.IsStaff,
		OfficeID:             core.Int64Ptr(d.OfficeID),
		OfficeName:           d.OfficeName,
		TransferToOfficeID:   int8Ptr(d.TransferToOfficeID),
		TransferToOfficeName: textValue(d.TransferToOfficeName),
		ImageID:              int8Ptr(d.ImageID),
		StaffID:              int8Ptr(d.StaffID),
		StaffName:            textValue(d.StaffName),
		SavingsProductID:     int8Ptr(d.DefaultSavingsProduct),
		SavingsAccountID:     int8Ptr(d.DefaultSavingsAccount),
		Timeline: &clientdata.ClientTimelineData{
			SubmittedOnDate: datePtr(d.SubmittedonDate),
			ActivatedOnDate: datePtr(d.ActivationDate),
			ClosedOnDate:    datePtr(d.ClosedonDate),
		},
	}
	if d.GenderCvID.Valid {
		gid := int64(d.GenderCvID.Int32)
		d2.Gender = clientdata.CodeValueDataInstance(gid, textValue(d.GenderValue))
	}
	if d.ClientTypeCvID.Valid {
		id := int64(d.ClientTypeCvID.Int32)
		d2.ClientType = clientdata.CodeValueDataInstance(id, textValue(d.ClientTypeValue))
	}
	if d.ClientClassificationCvID.Valid {
		id := int64(d.ClientClassificationCvID.Int32)
		d2.ClientClassification = clientdata.CodeValueDataInstance(id, textValue(d.ClassificationValue))
	}
	if d.LegalFormEnum.Valid {
		v := int(d.LegalFormEnum.Int32)
		if lf := clientdomain.LegalFormFromInt(&v); lf != nil {
			d2.LegalForm = clientdata.LegalFormEnumOption(*lf)
		}
	}
	return d2
}

func (s *ClientService) templateData(ctx context.Context, q *postgres.Queries) (clientdata.ClientData, error) {
	tpl := clientdata.ClientData{}
	offices, err := s.officeService.RetrieveAllOfficesForDropdown(ctx)
	if err != nil {
		return tpl, err
	}
	tpl.OfficeOptions = offices

	codeList := func(codeName string) ([]clientdata.CodeValueData, error) {
		rows, err := q.ListCodeValuesByCodeName(ctx, pgText(codeName))
		if err != nil {
			return nil, err
		}
		items := make([]clientdata.CodeValueData, 0, len(rows))
		for _, r := range rows {
			items = append(items, clientdata.CodeValueData{
				ID:          core.Int64Ptr(int64(r.ID)),
				Name:        textValue(r.CodeValue),
				Description: textValue(r.CodeDescription),
			})
		}
		return items, nil
	}
	if tpl.GenderOptions, err = codeList(clientapi.Gender); err != nil {
		return tpl, err
	}
	if tpl.ClientTypeOptions, err = codeList(clientapi.ClientType); err != nil {
		return tpl, err
	}
	if tpl.ClientClassificationOptions, err = codeList(clientapi.ClientClassification); err != nil {
		return tpl, err
	}
	if tpl.ClientNonPersonConstitutionOptions, err = codeList(clientapi.ClientNonPersonConstitution); err != nil {
		return tpl, err
	}
	if tpl.ClientNonPersonMainBusinessLineOptions, err = codeList(clientapi.ClientNonPersonMainBusinessLine); err != nil {
		return tpl, err
	}
	tpl.ClientLegalFormOptions = clientdata.LegalFormOptions()
	addressEnabled := false
	tpl.IsAddressEnabled = &addressEnabled
	return tpl, nil
}

func (s *ClientService) attachTemplate(ctx context.Context, q *postgres.Queries, data *clientdata.ClientData) error {
	tpl, err := s.templateData(ctx, q)
	if err != nil {
		return err
	}
	data.OfficeOptions = tpl.OfficeOptions
	data.StaffOptions = tpl.StaffOptions
	data.GenderOptions = tpl.GenderOptions
	data.ClientTypeOptions = tpl.ClientTypeOptions
	data.ClientClassificationOptions = tpl.ClientClassificationOptions
	data.ClientNonPersonConstitutionOptions = tpl.ClientNonPersonConstitutionOptions
	data.ClientNonPersonMainBusinessLineOptions = tpl.ClientNonPersonMainBusinessLineOptions
	data.ClientLegalFormOptions = tpl.ClientLegalFormOptions
	data.IsAddressEnabled = tpl.IsAddressEnabled
	return nil
}

func (s *ClientService) loadNonPerson(ctx context.Context, q *postgres.Queries, clientID int64) (*clientdata.ClientNonPersonData, error) {
	np, err := q.GetClientNonPersonByClientID(ctx, clientID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	data := &clientdata.ClientNonPersonData{
		IncorpNumber:           textValue(np.IncorpNo),
		IncorpValidityTillDate: datePtr(np.IncorpValidityTill),
		Remarks:                textValue(np.Remarks),
	}
	if np.ConstitutionCvID.Valid {
		id := int64(np.ConstitutionCvID.Int32)
		data.Constitution = clientdata.CodeValueDataInstance(id,
			codeValueName(ctx, q, clientapi.ClientNonPersonConstitution, &id))
		data.ConstitutionID = &id
	}
	if np.MainBusinessLineCvID.Valid {
		id := int64(np.MainBusinessLineCvID.Int32)
		data.MainBusinessLine = clientdata.CodeValueDataInstance(id,
			codeValueName(ctx, q, clientapi.ClientNonPersonMainBusinessLine, &id))
		data.MainBusinessLineID = &id
	}
	return data, nil
}

// RetrieveClient mirrors ClientReadPlatformServiceImpl.retrieveOne plus ClientsApiResource.retrieveOne.
func (s *ClientService) RetrieveClient(ctx context.Context, user *security.AuthenticatedUser, clientID int64, template bool) (clientdata.ClientData, error) {
	if err := user.ValidateHasReadPermission(clientapi.ClientResourceName); err != nil {
		return clientdata.ClientData{}, err
	}
	q := s.store.Query
	row, err := q.GetClientDetailByID(ctx, clientID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return clientdata.ClientData{}, clientdomain.NewClientNotFoundException(clientID)
		}
		return clientdata.ClientData{}, err
	}
	detail := detailFromGetRow(row)
	if !strings.HasPrefix(textValue(detail.OfficeHierarchy), user.Data.OfficeHierarchy) {
		return clientdata.ClientData{}, clientdomain.NewClientNotFoundException(clientID)
	}
	result := clientDataFromDetail(detail)
	np, err := s.loadNonPerson(ctx, q, clientID)
	if err != nil {
		return clientdata.ClientData{}, err
	}
	result.ClientNonPersonDetails = np
	if template {
		if err := s.attachTemplate(ctx, q, &result); err != nil {
			return clientdata.ClientData{}, err
		}
	}
	return result, nil
}

// RetrieveClientByExternalID resolves the client by external id and reuses RetrieveClient.
func (s *ClientService) RetrieveClientByExternalID(ctx context.Context, user *security.AuthenticatedUser, externalID string, template bool) (clientdata.ClientData, error) {
	if err := user.ValidateHasReadPermission(clientapi.ClientResourceName); err != nil {
		return clientdata.ClientData{}, err
	}
	ext := core.ProduceExternalID(externalID)
	if err := ext.ThrowExceptionIfEmpty(); err != nil {
		return clientdata.ClientData{}, err
	}
	row, err := s.store.Query.GetClientByExternalID(ctx, pgText(ext.GetValue()))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return clientdata.ClientData{}, clientdomain.NewClientNotFoundByExternalID(ext.GetValue())
		}
		return clientdata.ClientData{}, err
	}
	return s.RetrieveClient(ctx, user, row.ID, template)
}

// RetrieveClientIDByExternalID mirrors ClientReadPlatformService.retrieveClientIdByExternalId.
func (s *ClientService) RetrieveClientIDByExternalID(ctx context.Context, externalID string) (int64, error) {
	ext := core.ProduceExternalID(externalID)
	if err := ext.ThrowExceptionIfEmpty(); err != nil {
		return 0, err
	}
	row, err := s.store.Query.GetClientByExternalID(ctx, pgText(ext.GetValue()))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, clientdomain.NewClientNotFoundByExternalID(ext.GetValue())
		}
		return 0, err
	}
	return row.ID, nil
}

// RetrieveClients mirrors ClientReadPlatformServiceImpl.retrieveAll.
func (s *ClientService) RetrieveClients(ctx context.Context, user *security.AuthenticatedUser, p ClientSearchParameters) ([]clientdata.ClientData, int, error) {
	if err := user.ValidateHasReadPermission(clientapi.ClientResourceName); err != nil {
		return nil, 0, err
	}
	statuses, err := parseClientStatuses(p.Status)
	if err != nil {
		return nil, 0, err
	}
	if err := validateClientOrderBy(p.OrderBy); err != nil {
		return nil, 0, err
	}
	if p.SortOrder != "" && !strings.EqualFold(p.SortOrder, "ASC") && !strings.EqualFold(p.SortOrder, "DESC") {
		return nil, 0, &core.InputValidationException{Message: "invalid sortOrder value '" + p.SortOrder + "'"}
	}

	hierarchyPattern := user.Data.OfficeHierarchy + "%"
	rows, err := s.store.Query.ListClientDetailsByHierarchy(ctx, pgText(hierarchyPattern))
	if err != nil {
		return nil, 0, err
	}

	filtered := make([]clientdata.ClientData, 0, len(rows))
	for _, r := range rows {
		d := detailFromListRow(r)
		if p.OfficeID != nil && d.OfficeID != *p.OfficeID {
			continue
		}
		if p.ExternalID != "" && textValue(d.ExternalID) != p.ExternalID {
			continue
		}
		if p.DisplayName != "" && !strings.Contains(d.DisplayName, p.DisplayName) {
			continue
		}
		if len(statuses) > 0 && !statuses[int(d.StatusEnum)] {
			continue
		}
		if p.Firstname != "" && textValue(d.Firstname) != p.Firstname {
			continue
		}
		if p.Lastname != "" && textValue(d.Lastname) != p.Lastname {
			continue
		}
		if p.UnderHierarchy != "" && !strings.HasPrefix(textValue(d.OfficeHierarchy), p.UnderHierarchy) {
			continue
		}
		if p.LegalForm != nil && (!d.LegalFormEnum.Valid || int(d.LegalFormEnum.Int32) != *p.LegalForm) {
			continue
		}
		if p.StaffID != nil && (!d.StaffID.Valid || d.StaffID.Int64 != *p.StaffID) {
			continue
		}
		filtered = append(filtered, clientDataFromDetail(d))
	}

	if p.OrderBy != "" {
		ascending := !strings.EqualFold(p.SortOrder, "DESC")
		sort.SliceStable(filtered, func(i, j int) bool {
			a, b := filtered[i], filtered[j]
			cmp := compareClientData(a, b, p.OrderBy)
			if ascending {
				return cmp < 0
			}
			return cmp > 0
		})
	}

	total := len(filtered)
	start := 0
	if p.Offset != nil && *p.Offset > 0 {
		start = int(*p.Offset)
	}
	if start > total {
		start = total
	}
	end := total
	if p.Limit != nil && *p.Limit >= 0 {
		end = start + int(*p.Limit)
		if end > total {
			end = total
		}
	}
	pageItems := filtered[start:end]
	if pageItems == nil {
		pageItems = []clientdata.ClientData{}
	}
	return pageItems, total, nil
}

func parseClientStatuses(status string) (map[int]bool, error) {
	result := map[int]bool{}
	if status == "" {
		return result, nil
	}
	for _, token := range strings.Split(status, ",") {
		name := strings.TrimSpace(token)
		cs := clientdomain.ClientStatusFromString(name)
		if cs == clientdomain.StatusInvalid {
			msg := "The Status value '" + name + "' is not supported."
			err := core.ParameterErrorWithValue("validation.msg.client.status.value.is.not.supported", msg, "status", name)
			return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{err}}
		}
		result[cs.Value()] = true
	}
	return result, nil
}

func validateClientOrderBy(v string) error {
	switch v {
	case "", "id", "accountNo", "displayName", "officeName", "externalId", "status", "firstname", "lastname",
		"activationDate", "dateOfBirth", "officeJoiningDate", "staffName":
		return nil
	default:
		return &core.InputValidationException{Message: "invalid orderBy value '" + v + "'"}
	}
}

func compareClientData(a, b clientdata.ClientData, orderBy string) int {
	strCmp := func(x, y string) int {
		if x < y {
			return -1
		}
		if x > y {
			return 1
		}
		return 0
	}
	idVal := func(p *int64) int64 {
		if p == nil {
			return 0
		}
		return *p
	}
	switch orderBy {
	case "accountNo":
		return strCmp(a.AccountNo, b.AccountNo)
	case "displayName":
		return strCmp(a.DisplayName, b.DisplayName)
	case "officeName":
		return strCmp(a.OfficeName, b.OfficeName)
	case "externalId":
		return strCmp(a.ExternalID, b.ExternalID)
	case "firstname":
		return strCmp(a.Firstname, b.Firstname)
	case "lastname":
		return strCmp(a.Lastname, b.Lastname)
	case "staffName":
		return strCmp(a.StaffName, b.StaffName)
	case "status":
		x, y := int64(0), int64(0)
		if a.Status != nil {
			x = a.Status.ID
		}
		if b.Status != nil {
			y = b.Status.ID
		}
		return cmpInt(x, y)
	case "activationDate":
		return cmpDate(a.ActivationDate, b.ActivationDate)
	case "dateOfBirth":
		return cmpDate(a.DateOfBirth, b.DateOfBirth)
	case "officeJoiningDate":
		return cmpDate(a.ActivationDate, b.ActivationDate)
	default:
		return cmpInt(idVal(a.ID), idVal(b.ID))
	}
}

func cmpInt(a, b int64) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

func cmpDate(a, b *time.Time) int {
	if a == nil && b == nil {
		return 0
	}
	if a == nil {
		return -1
	}
	if b == nil {
		return 1
	}
	if a.Before(*b) {
		return -1
	}
	if a.After(*b) {
		return 1
	}
	return 0
}

// RetrieveClientTemplate mirrors ClientsApiResource.retrieveTemplate.
func (s *ClientService) RetrieveClientTemplate(ctx context.Context, user *security.AuthenticatedUser, officeID *int64, commandParam string) (clientdata.ClientData, error) {
	if err := user.ValidateHasReadPermission(clientapi.ClientResourceName); err != nil {
		return clientdata.ClientData{}, err
	}
	q := s.store.Query
	narrations := func(codeName string) (clientdata.ClientData, error) {
		rows, err := q.ListCodeValuesByCodeName(ctx, pgText(codeName))
		if err != nil {
			return clientdata.ClientData{}, err
		}
		items := make([]clientdata.CodeValueData, 0, len(rows))
		for _, r := range rows {
			items = append(items, clientdata.CodeValueData{
				ID:          core.Int64Ptr(int64(r.ID)),
				Name:        textValue(r.CodeValue),
				Description: textValue(r.CodeDescription),
			})
		}
		return clientdata.ClientData{Narrations: items}, nil
	}
	switch strings.ToLower(strings.TrimSpace(commandParam)) {
	case "close", "accepttransfer":
		return narrations(clientapi.ClientClosureReason)
	case "reject":
		return narrations(clientapi.ClientRejectReason)
	case "withdraw":
		return narrations(clientapi.ClientWithdrawReason)
	}
	return s.templateData(ctx, q)
}
