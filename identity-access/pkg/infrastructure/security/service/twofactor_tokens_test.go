package service_test

import (
	"testing"

	secservice "github.com/jbkolaka/fineract-go/identity-access/pkg/infrastructure/security/service"
)

func TestHashRefreshToken(t *testing.T) {
	h1 := secservice.HashRefreshToken("token-alpha")
	h2 := secservice.HashRefreshToken("token-alpha")
	h3 := secservice.HashRefreshToken("token-beta")
	if len(h1) != 64 {
		t.Fatalf("expected 64-char sha256 hex digest, got %d", len(h1))
	}
	if h1 != h2 {
		t.Fatal("hash must be deterministic")
	}
	if h1 == h3 {
		t.Fatal("different tokens must produce different hashes")
	}
}
