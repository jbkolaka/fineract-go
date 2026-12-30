package security_test

import (
	"testing"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/security"
)

func TestAccessTokenAndPermissions(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")
	data := security.AccessTokenData{
		UserID:          1,
		Username:        "mifos",
		OfficeID:        1,
		OfficeHierarchy: ".",
		Authenticated:   true,
		Permissions:     []string{"READ_CLIENT", "CREATE_OFFICE"},
		ExpiresAt:       time.Now().Add(time.Hour).Unix(),
	}
	tok, err := security.SignAccessToken(data, secret)
	if err != nil {
		t.Fatal(err)
	}
	ctx := security.NewPlatformSecurityContext(secret)
	user, err := ctx.AuthenticatedUser("Bearer " + tok)
	if err != nil {
		t.Fatal(err)
	}
	if err := user.ValidateHasReadPermission("CLIENT"); err != nil {
		t.Fatalf("expected READ_CLIENT allowed: %v", err)
	}
	if err := user.ValidateHasDeletePermission("CLIENT"); err == nil {
		t.Fatal("expected DELETE_CLIENT denied")
	}
	if err := user.ValidateAccessRights(".1.2."); err != nil {
		t.Fatalf("expected sub-office allowed: %v", err)
	}
	// ALL_FUNCTIONS_READ must only authorize READ, never CREATE/UPDATE/DELETE
	readOnlyUser := security.AuthenticatedUser{
		Data: security.AccessTokenData{
			UserID:        2,
			Username:      "auditor",
			Authenticated: true,
			Permissions:   []string{"ALL_FUNCTIONS_READ"},
		},
	}
	if err := readOnlyUser.ValidateHasReadPermission("LOAN"); err != nil {
		t.Fatalf("expected ALL_FUNCTIONS_READ to allow READ_LOAN: %v", err)
	}
	if err := readOnlyUser.ValidateHasCreatePermission("LOAN"); err == nil {
		t.Fatal("expected ALL_FUNCTIONS_READ to deny CREATE_LOAN")
	}
	if err := readOnlyUser.ValidateHasUpdatePermission("LOAN"); err == nil {
		t.Fatal("expected ALL_FUNCTIONS_READ to deny UPDATE_LOAN")
	}
	if err := readOnlyUser.ValidateHasDeletePermission("LOAN"); err == nil {
		t.Fatal("expected ALL_FUNCTIONS_READ to deny DELETE_LOAN")
	}
	// Wrong secret rejected
	if _, err := security.VerifyAccessToken(tok, []byte("wrong-secret-wrong-secret-wrong!")); err == nil {
		t.Fatal("expected wrong secret to fail verification")
	}
	// Expired token rejected
	data.ExpiresAt = time.Now().Add(-time.Minute).Unix()
	expired, _ := security.SignAccessToken(data, secret)
	if _, err := security.VerifyAccessToken(expired, secret); err == nil {
		t.Fatal("expected expired token to fail verification")
	}
}

func TestTOTPAndPasswordPolicy(t *testing.T) {
	secret, err := security.GenerateTOTPSecret()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	code, err := security.ComputeTOTP(secret, now, 6, 30*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if !security.VerifyTOTP(secret, code, now, 1) {
		t.Fatal("expected freshly computed TOTP code to verify")
	}
	if security.VerifyTOTP(secret, "000000", now.Add(10*time.Minute), 0) && code == "000000" {
		t.Log("rare collision skipped")
	} else if code != "000000" && security.VerifyTOTP(secret, "000000", now, 0) {
		t.Fatal("expected invalid TOTP code to fail")
	}

	if err := security.ValidatePasswordPolicy("Abcd1234!", 8, 50, true, true, true, true); err != nil {
		t.Fatalf("expected strong password valid: %v", err)
	}
	if err := security.ValidatePasswordPolicy("weak", 8, 50, true, true, true, true); err == nil {
		t.Fatal("expected weak password rejected")
	}
}
