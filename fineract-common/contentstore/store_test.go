package contentstore_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"

	"github.com/jbkolaka/fineract-go/fineract-common/contentstore"
)

func TestLocalFileStore(t *testing.T) {
	store, err := contentstore.NewLocalFileStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	payload := []byte("hello fineract document")
	obj, err := store.Save(ctx, contentstore.StoreRequest{
		Tenant:      "default",
		EntityType:  "clients",
		EntityID:    "42",
		FileName:    "kyc.txt",
		ContentType: "text/plain",
		MaxBytes:    1024,
		AllowedMIME: []string{"text/plain", "application/pdf"},
		Reader:      bytes.NewReader(payload),
	})
	if err != nil {
		t.Fatal(err)
	}
	if obj.Size != int64(len(payload)) || obj.SHA256 == "" {
		t.Fatalf("unexpected object metadata: %+v", obj)
	}
	rc, err := store.Open(ctx, obj.Location)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := io.ReadAll(rc)
	_ = rc.Close()
	if !bytes.Equal(got, payload) {
		t.Fatalf("content mismatch: %q", got)
	}
	// Reject path traversal
	if _, err := store.Open(ctx, "../../../etc/passwd"); !errors.Is(err, contentstore.ErrInvalidPath) {
		t.Fatalf("expected ErrInvalidPath, got %v", err)
	}
	// Reject disallowed MIME
	if _, err := store.Save(ctx, contentstore.StoreRequest{
		Tenant: "default", EntityType: "clients", EntityID: "42",
		FileName: "bad.exe", ContentType: "application/x-msdownload",
		AllowedMIME: []string{"text/plain"}, Reader: bytes.NewReader(payload),
	}); !errors.Is(err, contentstore.ErrDisallowedMIME) {
		t.Fatalf("expected ErrDisallowedMIME, got %v", err)
	}
	// Reject oversized file
	if _, err := store.Save(ctx, contentstore.StoreRequest{
		Tenant: "default", EntityType: "clients", EntityID: "42",
		FileName: "big.txt", ContentType: "text/plain", MaxBytes: 5,
		Reader: bytes.NewReader(payload),
	}); !errors.Is(err, contentstore.ErrFileTooLarge) {
		t.Fatalf("expected ErrFileTooLarge, got %v", err)
	}
	// Delete + not found
	if err := store.Delete(ctx, obj.Location); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Open(ctx, obj.Location); !errors.Is(err, contentstore.ErrObjectNotFound) {
		t.Fatalf("expected ErrObjectNotFound, got %v", err)
	}
}
