package contentstore

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

var (
	ErrInvalidPath     = errors.New("contentstore: invalid or unsafe path")
	ErrFileTooLarge    = errors.New("contentstore: file exceeds maximum allowed size")
	ErrDisallowedMIME  = errors.New("contentstore: content type is not allowed")
	ErrObjectNotFound  = errors.New("contentstore: object not found")
)

// StoreRequest describes an object upload.
type StoreRequest struct {
	Tenant      string
	EntityType  string
	EntityID    string
	FileName    string
	ContentType string
	MaxBytes    int64
	AllowedMIME []string
	Reader      io.Reader
}

// StoredObject describes a persisted object.
type StoredObject struct {
	Location    string
	Size        int64
	SHA256      string
	ContentType string
}

// ContentStore mirrors Fineract's infrastructure/contentstore storage backend contract.
type ContentStore interface {
	Save(ctx context.Context, req StoreRequest) (StoredObject, error)
	Open(ctx context.Context, location string) (io.ReadCloser, error)
	Delete(ctx context.Context, location string) error
}

// SanitizeSegment rejects path traversal segments.
func SanitizeSegment(seg string) (string, error) {
	s := strings.TrimSpace(seg)
	if s == "" || s == "." || s == ".." || strings.ContainsAny(s, `/\:`+"\x00") {
		return "", ErrInvalidPath
	}
	return s, nil
}

// ValidatePolicy verifies MIME allowlist rules.
func ValidatePolicy(contentType string, allowed []string) error {
	if len(allowed) == 0 {
		return nil
	}
	ct := strings.ToLower(strings.TrimSpace(strings.Split(contentType, ";")[0]))
	for _, a := range allowed {
		if strings.ToLower(strings.TrimSpace(a)) == ct {
			return nil
		}
	}
	return fmt.Errorf("%w: %s", ErrDisallowedMIME, ct)
}

// LocalFileStore persists documents safely inside a root directory with path-traversal protection.
type LocalFileStore struct {
	RootDir string
}

func NewLocalFileStore(rootDir string) (*LocalFileStore, error) {
	abs, err := filepath.Abs(rootDir)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(abs, 0o750); err != nil {
		return nil, err
	}
	return &LocalFileStore{RootDir: abs}, nil
}

func (s *LocalFileStore) resolve(rel string) (string, error) {
	if strings.TrimSpace(rel) == "" || filepath.IsAbs(rel) {
		return "", ErrInvalidPath
	}
	clean := filepath.Clean(rel)
	full := filepath.Join(s.RootDir, clean)
	prefix := s.RootDir + string(os.PathSeparator)
	if full != s.RootDir && !strings.HasPrefix(full, prefix) {
		return "", ErrInvalidPath
	}
	return full, nil
}

func (s *LocalFileStore) Save(_ context.Context, req StoreRequest) (StoredObject, error) {
	if err := ValidatePolicy(req.ContentType, req.AllowedMIME); err != nil {
		return StoredObject{}, err
	}
	tenant, err := SanitizeSegment(req.Tenant)
	if err != nil {
		return StoredObject{}, err
	}
	entity, err := SanitizeSegment(req.EntityType)
	if err != nil {
		return StoredObject{}, err
	}
	id, err := SanitizeSegment(req.EntityID)
	if err != nil {
		return StoredObject{}, err
	}
	fname, err := SanitizeSegment(filepath.Base(req.FileName))
	if err != nil {
		return StoredObject{}, err
	}
	rel := filepath.Join(tenant, entity, id, fname)
	full, err := s.resolve(rel)
	if err != nil {
		return StoredObject{}, err
	}
	if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
		return StoredObject{}, err
	}
	tmp, err := os.CreateTemp(filepath.Dir(full), ".upload-*")
	if err != nil {
		return StoredObject{}, err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()

	h := sha256.New()
	var reader io.Reader = req.Reader
	if req.MaxBytes > 0 {
		reader = io.LimitReader(req.Reader, req.MaxBytes+1)
	}
	n, err := io.Copy(io.MultiWriter(tmp, h), reader)
	if err != nil {
		_ = tmp.Close()
		return StoredObject{}, err
	}
	if req.MaxBytes > 0 && n > req.MaxBytes {
		_ = tmp.Close()
		return StoredObject{}, ErrFileTooLarge
	}
	if err := tmp.Close(); err != nil {
		return StoredObject{}, err
	}
	if err := os.Rename(tmpName, full); err != nil {
		return StoredObject{}, err
	}
	cleanup = false
	return StoredObject{
		Location:    filepath.ToSlash(rel),
		Size:        n,
		SHA256:      hex.EncodeToString(h.Sum(nil)),
		ContentType: req.ContentType,
	}, nil
}

func (s *LocalFileStore) Open(_ context.Context, location string) (io.ReadCloser, error) {
	full, err := s.resolve(filepath.FromSlash(location))
	if err != nil {
		return nil, err
	}
	f, err := os.Open(full)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrObjectNotFound
	}
	return f, err
}

func (s *LocalFileStore) Delete(_ context.Context, location string) error {
	full, err := s.resolve(filepath.FromSlash(location))
	if err != nil {
		return err
	}
	if err := os.Remove(full); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
