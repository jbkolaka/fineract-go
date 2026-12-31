package service

import (
	"context"
	"crypto/rand"
	"errors"
	"math/big"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	officedomain "github.com/jbkolaka/fineract-go/client-organisation/pkg/organisation/office/domain"
	clientapi "github.com/jbkolaka/fineract-go/client-organisation/pkg/portfolio/client/api"
	clientdomain "github.com/jbkolaka/fineract-go/client-organisation/internal/portfolio/client/domain"
	"github.com/jbkolaka/fineract-go/client-organisation/internal/store/postgres"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

func pgText(v string) pgtype.Text {
	if strings.TrimSpace(v) == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: strings.TrimSpace(v), Valid: true}
}

func textValue(t pgtype.Text) string {
	if !t.Valid {
		return ""
	}
	return t.String
}

func pgDatePtr(v *time.Time) pgtype.Date {
	if v == nil {
		return pgtype.Date{}
	}
	return pgtype.Date{Time: v.UTC(), Valid: true}
}

func datePtr(d pgtype.Date) *time.Time {
	if !d.Valid {
		return nil
	}
	t := d.Time.UTC()
	return &t
}

func pgInt8(v *int64) pgtype.Int8 {
	if v == nil {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: *v, Valid: true}
}

func int8Ptr(v pgtype.Int8) *int64 {
	if !v.Valid {
		return nil
	}
	n := v.Int64
	return &n
}

func pgInt4(v *int64) pgtype.Int4 {
	if v == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: int32(*v), Valid: true}
}

func pgInt4FromInt(v *int) pgtype.Int4 {
	if v == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: int32(*v), Valid: true}
}

func int4Ptr(v pgtype.Int4) *int64 {
	if !v.Valid {
		return nil
	}
	n := int64(v.Int32)
	return &n
}

func int4AsIntPtr(v pgtype.Int4) *int {
	if !v.Valid {
		return nil
	}
	n := int(v.Int32)
	return &n
}

func businessLocalDate() time.Time {
	now := time.Now().UTC()
	return core.Date(now.Year(), now.Month(), now.Day())
}

func randomAccountNo(length int) string {
	const digits = "0123456789"
	out := make([]byte, length)
	for i := range out {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(digits))))
		if err != nil {
			out[i] = '0'
			continue
		}
		out[i] = digits[n.Int64()]
	}
	return string(out)
}

func (s *ClientService) loadOffice(ctx context.Context, q *postgres.Queries, officeID int64) (*officedomain.Office, error) {
	row, err := q.GetOfficeByID(ctx, officeID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &officedomain.OfficeNotFoundException{ID: &officeID}
		}
		return nil, err
	}
	o := &officedomain.Office{
		ID:         row.ID,
		Name:       row.Name,
		Hierarchy:  textValue(row.Hierarchy),
		ExternalID: core.ProduceExternalID(textValue(row.ExternalID)),
	}
	if row.OpeningDate.Valid {
		o.OpeningDate = row.OpeningDate.Time.UTC()
	}
	return o, nil
}

func clientFromModel(m postgres.MClient) *clientdomain.Client {
	c := &clientdomain.Client{
		ID:                     m.ID,
		AccountNumber:          m.AccountNo,
		ExternalID:             core.ProduceExternalID(textValue(m.ExternalID)),
		Status:                 int(m.StatusEnum),
		SubStatusID:            int4Ptr(m.SubStatus),
		ActivationDate:         datePtr(m.ActivationDate),
		OfficeJoiningDate:      datePtr(m.OfficeJoiningDate),
		OfficeID:               m.OfficeID,
		TransferToOfficeID:     int8Ptr(m.TransferToOfficeID),
		StaffID:                int8Ptr(m.StaffID),
		Firstname:              textValue(m.Firstname),
		Middlename:             textValue(m.Middlename),
		Lastname:               textValue(m.Lastname),
		Fullname:               textValue(m.Fullname),
		DisplayName:            m.DisplayName,
		MobileNo:               textValue(m.MobileNo),
		EmailAddress:           textValue(m.EmailAddress),
		IsStaff:                m.IsStaff,
		GenderID:               int4Ptr(m.GenderCvID),
		DateOfBirth:            datePtr(m.DateOfBirth),
		ImageID:                int8Ptr(m.ImageID),
		ClosureReasonID:        int4Ptr(m.ClosureReasonCvID),
		ClosureDate:            datePtr(m.ClosedonDate),
		ClosedBy:               int8Ptr(m.ClosedonUserid),
		SubmittedOnDate:        datePtr(m.SubmittedonDate),
		SubmittedOnUserID:      int8Ptr(m.SubmittedonUserid),
		ActivatedBy:            int8Ptr(m.ActivatedonUserid),
		DefaultSavingsProduct:  int8Ptr(m.DefaultSavingsProduct),
		DefaultSavingsAccount:  int8Ptr(m.DefaultSavingsAccount),
		ClientTypeID:           int4Ptr(m.ClientTypeCvID),
		ClientClassificationID: int4Ptr(m.ClientClassificationCvID),
		RejectionReasonID:      int4Ptr(m.RejectReasonCvID),
		RejectionDate:          datePtr(m.RejectedonDate),
		RejectedBy:             int8Ptr(m.RejectedonUserid),
		WithdrawalReasonID:     int4Ptr(m.WithdrawReasonCvID),
		WithdrawalDate:         datePtr(m.WithdrawnOnDate),
		WithdrawnBy:            int8Ptr(m.WithdrawOnUserid),
		ReactivateDate:         datePtr(m.ReactivatedOnDate),
		ReactivatedBy:          int8Ptr(m.ReactivatedOnUserid),
		LegalForm:              int4AsIntPtr(m.LegalFormEnum),
		ReopenedDate:           datePtr(m.ReopenedOnDate),
		ReopenedBy:             int8Ptr(m.ReopenedByUserid),
	}
	return c
}

func (s *ClientService) enrichWithOffice(ctx context.Context, q *postgres.Queries, c *clientdomain.Client) error {
	office, err := s.loadOffice(ctx, q, c.OfficeID)
	if err != nil {
		return err
	}
	c.OfficeName = office.Name
	c.OfficeHierarchy = office.Hierarchy
	if !office.OpeningDate.IsZero() {
		od := office.OpeningDate
		c.OfficeOpeningDate = &od
	}
	return nil
}

func (s *ClientService) findClient(ctx context.Context, q *postgres.Queries, clientID int64) (*clientdomain.Client, error) {
	m, err := q.GetClientByID(ctx, clientID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, clientdomain.NewClientNotFoundException(clientID)
		}
		return nil, err
	}
	c := clientFromModel(m)
	if err := s.enrichWithOffice(ctx, q, c); err != nil {
		return nil, err
	}
	return c, nil
}

func validateCodeValue(ctx context.Context, q *postgres.Queries, codeName string, id int64) error {
	_, err := q.GetCodeValueByCodeNameAndID(ctx, postgres.GetCodeValueByCodeNameAndIDParams{
		CodeName: pgText(codeName),
		ID:       int32(id),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return &clientdomain.CodeValueNotFoundException{CodeName: codeName, ID: id}
		}
		return err
	}
	return nil
}

func codeValueName(ctx context.Context, q *postgres.Queries, codeName string, id *int64) string {
	if id == nil {
		return ""
	}
	row, err := q.GetCodeValueByCodeNameAndID(ctx, postgres.GetCodeValueByCodeNameAndIDParams{
		CodeName: pgText(codeName),
		ID:       int32(*id),
	})
	if err != nil {
		return ""
	}
	return textValue(row.CodeValue)
}

func validateStaffForOfficeHierarchy(ctx context.Context, q *postgres.Queries, staffID int64, officeHierarchy string) error {
	row, err := q.GetStaffByID(ctx, staffID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return &clientdomain.StaffNotFoundException{ID: staffID}
		}
		return err
	}
	if !strings.HasPrefix(officeHierarchy, textValue(row.Hierarchy)) {
		return &clientdomain.StaffNotFoundException{ID: staffID}
	}
	return nil
}

func handleClientDataIntegrityIssues(cmd *core.JsonCommand, err error) error {
	if err != nil {
		msg := err.Error()
		switch {
		case strings.Contains(msg, "external_id"):
			externalID := ""
			if cmd != nil {
				externalID = cmd.ExtractString(clientapi.ExternalIDParamName)
			}
			return &core.PlatformDataIntegrityException{
				GlobalisationMessageCode: "error.msg.client.duplicate.externalId",
				DefaultUserMessage:       "Client with externalId `" + externalID + "` already exists",
				ParameterName:            "externalId",
				Args:                     []any{externalID},
			}
		case strings.Contains(msg, "account_no"):
			accountNo := ""
			if cmd != nil {
				accountNo = cmd.ExtractString(clientapi.AccountNoParamName)
			}
			return &core.PlatformDataIntegrityException{
				GlobalisationMessageCode: "error.msg.client.duplicate.accountNo",
				DefaultUserMessage:       "Client with accountNo `" + accountNo + "` already exists",
				ParameterName:            "accountNo",
				Args:                     []any{accountNo},
			}
		case strings.Contains(msg, "mobile_no"):
			mobileNo := ""
			if cmd != nil {
				mobileNo = cmd.ExtractString(clientapi.MobileNoParamName)
			}
			return &core.PlatformDataIntegrityException{
				GlobalisationMessageCode: "error.msg.client.duplicate.mobileNo",
				DefaultUserMessage:       "Client with mobileNo `" + mobileNo + "` already exists",
				ParameterName:            "mobileNo",
				Args:                     []any{mobileNo},
			}
		}
	}
	return &core.PlatformDataIntegrityException{
		GlobalisationMessageCode: "error.msg.client.unknown.data.integrity.issue",
		DefaultUserMessage:       "Unknown data integrity issue with resource: " + strconv.Quote(errorMessage(err)),
	}
}

func errorMessage(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
