package notifsvc

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/contentstore"
)

func TestNextEventRetryState(t *testing.T) {
	now := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)

	status, retries, nextAt := NextEventRetryState(0, 3, now)
	if status != EventStatusQueued || retries != 1 || nextAt == nil || !nextAt.After(now) {
		t.Fatalf("unexpected retry 1 state: status=%s retries=%d nextAt=%v", status, retries, nextAt)
	}
	status, retries, nextAt = NextEventRetryState(2, 3, now)
	if status != EventStatusDLQ || retries != 3 || nextAt != nil {
		t.Fatalf("expected DLQ on final retry, got status=%s retries=%d nextAt=%v", status, retries, nextAt)
	}
}

func TestContentStoreSafetyGuards(t *testing.T) {
	dir := t.TempDir()
	cs, err := contentstore.NewLocalFileStore(dir)
	if err != nil {
		t.Fatalf("create store: %v", err)
	}
	// Disallowed MIME
	_, err = cs.Save(context.Background(), contentstore.StoreRequest{
		Tenant: "default", EntityType: "clients", EntityID: "1",
		FileName: "evil.sh", ContentType: "application/x-sh",
		MaxBytes: 1024, AllowedMIME: DefaultAllowedDocumentMIME,
		Reader: bytes.NewBufferString("echo hi"),
	})
	if err == nil {
		t.Fatal("expected disallowed MIME error")
	}
	// Path traversal
	_, err = cs.Save(context.Background(), contentstore.StoreRequest{
		Tenant: "..", EntityType: "clients", EntityID: "1",
		FileName: "ok.txt", ContentType: "text/plain",
		MaxBytes: 1024, AllowedMIME: DefaultAllowedDocumentMIME,
		Reader: bytes.NewBufferString("hello"),
	})
	if err == nil {
		t.Fatal("expected path traversal error")
	}
	// Valid upload
	obj, err := cs.Save(context.Background(), contentstore.StoreRequest{
		Tenant: "default", EntityType: "clients", EntityID: "42",
		FileName: "note.txt", ContentType: "text/plain",
		MaxBytes: 1024, AllowedMIME: DefaultAllowedDocumentMIME,
		Reader: bytes.NewBufferString("hello"),
	})
	if err != nil {
		t.Fatalf("expected valid save, got %v", err)
	}
	if obj.Size != 5 || obj.SHA256 == "" {
		t.Fatalf("unexpected stored object: %+v", obj)
	}
}
