package service

import (
	"context"
	"errors"

	"github.com/jbkolaka/fineract-go/client-organisation/internal/store/postgres"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// ClientIdentifierData mirrors ClientIdentifierData DTO for KYC documents.
type ClientIdentifierData struct {
	ID               int64  `json:"id"`
	ClientID         int64  `json:"clientId"`
	DocumentTypeID   int32  `json:"documentTypeId"`
	DocumentTypeName string `json:"documentTypeName"`
	DocumentKey      string `json:"documentKey"`
	Description      string `json:"description,omitempty"`
	Status           int32  `json:"status"`
}

// NoteData mirrors org.apache.fineract.portfolio.note.data.NoteData.
type NoteData struct {
	ID        int64  `json:"id"`
	ClientID  *int64 `json:"clientId,omitempty"`
	GroupID   *int64 `json:"groupId,omitempty"`
	OfficeID  *int64 `json:"officeId,omitempty"`
	NoteType  int16  `json:"noteType"`
	Note      string `json:"note"`
	CreatedBy *int64 `json:"createdById,omitempty"`
	CreatedAt string `json:"createdOn"`
}

type IdentifierAndNoteService struct {
	store *postgres.Store
}

func NewIdentifierAndNoteService(store *postgres.Store) *IdentifierAndNoteService {
	return &IdentifierAndNoteService{store: store}
}

func (s *IdentifierAndNoteService) ListIdentifiers(ctx context.Context, user *security.AuthenticatedUser, clientID int64) ([]ClientIdentifierData, error) {
	if err := user.ValidateHasReadPermission("CLIENTIDENTIFIER"); err != nil {
		return nil, err
	}
	rows, err := s.store.Query.ListClientIdentifiers(ctx, clientID)
	if err != nil {
		return nil, err
	}
	out := make([]ClientIdentifierData, 0, len(rows))
	for _, r := range rows {
		out = append(out, ClientIdentifierData{
			ID:               r.ID,
			ClientID:         r.ClientID,
			DocumentTypeID:   r.DocumentTypeID,
			DocumentTypeName: r.DocumentTypeName.String,
			DocumentKey:      r.DocumentKey,
			Description:      r.Description.String,
			Status:           r.Status,
		})
	}
	return out, nil
}

func (s *IdentifierAndNoteService) CreateIdentifier(ctx context.Context, user *security.AuthenticatedUser, clientID int64, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasCreatePermission("CLIENTIDENTIFIER"); err != nil {
		return nil, err
	}
	docType := cmd.ExtractIntegerSansLocale("documentTypeId")
	docKey := cmd.ExtractString("documentKey")
	if docType == nil || *docType <= 0 || docKey == "" {
		return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.clientidentifier.required", "documentTypeId and documentKey are required.", "documentKey"),
		}}
	}
	status := int32(200)
	if st := cmd.ExtractIntegerSansLocale("status"); st != nil {
		status = int32(*st)
	}
	id, err := s.store.Query.CreateClientIdentifier(ctx, postgres.CreateClientIdentifierParams{
		ClientID:       clientID,
		DocumentTypeID: int32(*docType),
		DocumentKey:    docKey,
		Description:    postgres.Text(cmd.ExtractString("description")),
		Status:         status,
	})
	if err != nil {
		if postgres.IsUniqueViolation(err) {
			return nil, &core.PlatformDataIntegrityException{
				GlobalisationMessageCode: "error.msg.client.identifier.duplicate",
				DefaultUserMessage:       "Client identifier with this document type and key already exists.",
			}
		}
		return nil, err
	}
	return &core.CommandProcessingResult{ClientID: &clientID, ResourceID: &id}, nil
}

func (s *IdentifierAndNoteService) DeleteIdentifier(ctx context.Context, user *security.AuthenticatedUser, clientID, identifierID int64) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasDeletePermission("CLIENTIDENTIFIER"); err != nil {
		return nil, err
	}
	n, err := s.store.Query.DeleteClientIdentifier(ctx, postgres.DeleteClientIdentifierParams{ID: identifierID, ClientID: clientID})
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, &core.ResourceNotFoundException{GlobalisationMessageCode: "error.msg.clientidentifier.id.invalid", DefaultUserMessage: "Identifier not found."}
	}
	return &core.CommandProcessingResult{ClientID: &clientID, ResourceID: &identifierID}, nil
}

func (s *IdentifierAndNoteService) ListClientNotes(ctx context.Context, user *security.AuthenticatedUser, clientID int64) ([]NoteData, error) {
	if err := user.ValidateHasReadPermission("CLIENTNOTE"); err != nil {
		return nil, err
	}
	rows, err := s.store.Query.ListNotesByClient(ctx, pgtype.Int8{Int64: clientID, Valid: true})
	if err != nil {
		return nil, err
	}
	out := make([]NoteData, 0, len(rows))
	for _, r := range rows {
		out = append(out, noteFromRow(r))
	}
	return out, nil
}

func (s *IdentifierAndNoteService) CreateClientNote(ctx context.Context, user *security.AuthenticatedUser, clientID int64, cmd *core.JsonCommand) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasCreatePermission("CLIENTNOTE"); err != nil {
		return nil, err
	}
	text := cmd.ExtractString("note")
	if text == "" {
		return nil, &core.PlatformApiDataValidationException{Errors: []core.ApiParameterError{
			core.ParameterError("validation.msg.note.cannot.be.blank", "note is required.", "note"),
		}}
	}
	id, err := s.store.Query.CreateNote(ctx, postgres.CreateNoteParams{
		ClientID:     pgtype.Int8{Int64: clientID, Valid: true},
		NoteTypeEnum: 100,
		Note:         text,
		CreatedByID:  pgtype.Int8{Int64: user.Data.UserID, Valid: user.Data.UserID > 0},
	})
	if err != nil {
		return nil, err
	}
	return &core.CommandProcessingResult{ClientID: &clientID, ResourceID: &id}, nil
}

func (s *IdentifierAndNoteService) DeleteNote(ctx context.Context, user *security.AuthenticatedUser, noteID int64) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasDeletePermission("CLIENTNOTE"); err != nil {
		return nil, err
	}
	n, err := s.store.Query.DeleteNote(ctx, noteID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, &core.ResourceNotFoundException{GlobalisationMessageCode: "error.msg.note.id.invalid", DefaultUserMessage: "Note not found."}
		}
		return nil, err
	}
	if n == 0 {
		return nil, &core.ResourceNotFoundException{GlobalisationMessageCode: "error.msg.note.id.invalid", DefaultUserMessage: "Note not found."}
	}
	return &core.CommandProcessingResult{ResourceID: &noteID}, nil
}

func noteFromRow(r postgres.MNote) NoteData {
	d := NoteData{
		ID:        r.ID,
		NoteType:  r.NoteTypeEnum,
		Note:      r.Note,
		CreatedAt: r.CreatedAt.Time.UTC().Format("2006-01-02T15:04:05Z"),
	}
	if r.ClientID.Valid {
		v := r.ClientID.Int64
		d.ClientID = &v
	}
	if r.GroupID.Valid {
		v := r.GroupID.Int64
		d.GroupID = &v
	}
	if r.OfficeID.Valid {
		v := r.OfficeID.Int64
		d.OfficeID = &v
	}
	if r.CreatedByID.Valid {
		v := r.CreatedByID.Int64
		d.CreatedBy = &v
	}
	return d
}
