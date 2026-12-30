package security_test

import (
	"crypto/rand"
	"crypto/rsa"
	"testing"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/security"
)

func TestRS256AndJWKS(t *testing.T) {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	jwks := security.JWKS{Keys: []security.JWK{security.PublicJWK("key-1", &priv.PublicKey)}}
	pub, err := jwks.FindRSAKey("key-1")
	if err != nil {
		t.Fatalf("expected JWK lookup to succeed: %v", err)
	}
	data := security.AccessTokenData{
		UserID:        42,
		Username:      "svc-user",
		OfficeID:      1,
		Authenticated: true,
		Permissions:   []string{"READ_LOAN"},
		ExpiresAt:     time.Now().Add(time.Hour).Unix(),
	}
	tok, err := security.SignRS256AccessToken(data, priv, "key-1")
	if err != nil {
		t.Fatal(err)
	}
	got, err := security.VerifyRS256AccessToken(tok, pub)
	if err != nil {
		t.Fatalf("expected RS256 verify to succeed: %v", err)
	}
	if got.UserID != 42 || got.Username != "svc-user" {
		t.Fatalf("unexpected token claims: %+v", got)
	}
	// Wrong key rejected
	other, _ := rsa.GenerateKey(rand.Reader, 2048)
	if _, err := security.VerifyRS256AccessToken(tok, &other.PublicKey); err == nil {
		t.Fatal("expected wrong RSA key to fail verification")
	}
	// Unknown kid rejected
	if _, err := jwks.FindRSAKey("missing"); err == nil {
		t.Fatal("expected missing kid to fail")
	}
}
