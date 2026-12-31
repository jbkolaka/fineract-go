package notifsvc

import (
	"context"
	"errors"
	"io"
	"strings"

	"github.com/jbkolaka/fineract-go/fineract-common/contentstore"
	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
	"github.com/jackc/pgx/v5"
	"github.com/jbkolaka/fineract-go/notifications-events/internal/store/postgres"
)

const MaxDocumentBytes int64 = 10 << 20 // 10 MiB

var DefaultAllowedDocumentMIME = []string{
	"application/pdf",
	"image/png",
	"image/jpeg",
	"image/webp",
	"text/plain",
	"text/csv",
	"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
}

type DocumentData struct {
	ID               int64  `json:"id"`
	ParentEntityType string `json:"parentEntityType"`
	ParentEntityID   int64  `json:"parentEntityId"`
	Name             string `json:"name"`
	FileName         string `json:"fileName"`
	Size             int64  `json:"size"`
	Type             string `json:"type"`
	Description      string `json:"description,omitempty"`
	SHA256           string `json:"sha256,omitempty"`
}

type DocumentService struct {
	store *postgres.Store
	cs    contentstore.ContentStore
}

func NewDocumentService(store *postgres.Store, cs contentstore.ContentStore) *DocumentService {
	return &DocumentService{store: store, cs: cs}
}

func (s *DocumentService) List(ctx context.Context, user *security.AuthenticatedUser, entityType string, entityID int64) ([]DocumentData, error) {
	if err := user.ValidateHasReadPermission("DOCUMENT"); err != nil {
		return nil, err
	}
	rows, err := s.store.Query.ListDocumentsByParent(ctx, postgres.ListDocumentsByParentParams{
		ParentEntityType: strings.ToLower(strings.TrimSpace(entityType)),
		ParentEntityID:   entityID,
	})
	if err != nil {
		return nil, err
	}
	out := make([]DocumentData, 0, len(rows))
	for _, r := range rows {
		out = append(out, DocumentData{
			ID:               r.ID,
			ParentEntityType: r.ParentEntityType,
			ParentEntityID:   r.ParentEntityID,
			Name:             r.Name,
			FileName:         r.FileName,
			Size:             r.Size,
			Type:             r.Type,
			Description:      r.Description.String,
			SHA256:           r.Sha256.String,
		})
	}
	return out, nil
}

func (s *DocumentService) Upload(ctx context.Context, user *security.AuthenticatedUser, entityType string, entityID int64, entityIDStr, name, fileName, contentType, description string, r io.Reader) (*core.CommandProcessingResult, error) {
	if err := user.ValidateHasCreatePermission("DOCUMENT"); err != nil {
		return nil, err
	}
	saved, err := s.cs.Save(ctx, contentstore.StoreRequest{
		Tenant:      core.TenantIDFromContext(ctx),
		EntityType:  entityType,
		EntityID:    entityIDStr,
		FileName:    fileName,
		ContentType: contentType,
		MaxBytes:    MaxDocumentBytes,
		AllowedMIME: DefaultAllowedDocumentMIME,
		Reader:      r,
	})
	if err != nil {
		return nil, &core.PlatformApiDataValidationException{
			Errors: []core.ApiParameterError{
				core.ParameterError("validation.msg.document.upload.invalid", err.Error(), "file"),
			},
		}
	}
	id, err := s.store.Query.CreateDocument(ctx, postgres.CreateDocumentParams{
		ParentEntityType: strings.ToLower(strings.TrimSpace(entityType)),
		ParentEntityID:   entityID,
		Name:             strings.TrimSpace(name),
		FileName:         strings.TrimSpace(fileName),
		Size:             saved.Size,
		Type:             saved.ContentType,
		Description:      postgres.Text(description),
		Location:         saved.Location,
		StorageTypeEnum:  1,
		Sha256:           postgres.Text(saved.SHA256),
	})
	if err != nil {
		_ = s.cs.Delete(ctx, saved.Location)
		return nil, err
	}
	return &core.CommandProcessingResult{ResourceID: &id}, nil
}

func (s *DocumentService) OpenAttachment(ctx context.Context, user *security.AuthenticatedUser, docID int64) (DocumentData, io.ReadCloser, error) {
	if err := user.ValidateHasReadPermission("DOCUMENT"); err != nil {
		return DocumentData{}, nil, err
	}
	r, err := s.store.Query.GetDocumentByID(ctx, docID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return DocumentData{}, nil, &core.ResourceNotFoundException{
				GlobalisationMessageCode: "error.msg.document.id.invalid",
				DefaultUserMessage:       "Document not found.",
			}
		}
		return DocumentData{}, nil, err
	}
	rc, err := s.cs.Open(ctx, r.Location)
	if err != nil {
		return DocumentData{}, nil, &core.ResourceNotFoundException{
			GlobalisationMessageCode: "error.msg.document.content.missing",
			DefaultUserMessage:       "Document attachment missing from storage.",
		}
	}
	return DocumentData{
		ID:               r.ID,
		ParentEntityType: r.ParentEntityType,
		ParentEntityID:   r.ParentEntityID,
		Name:             r.Name,
		FileName:         r.FileName,
		Size:             r.Size,
		Type:             r.Type,
		Description:      r.Description.String,
		SHA256:           r.Sha256.String,
	}, rc, nil
}
