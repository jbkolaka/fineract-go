package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
	"github.com/jbkolaka/fineract-go/fineract-common/security"
	"github.com/jbkolaka/fineract-go/identity-access/internal/store/postgres"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// TwoFactorSetupResponse returns the generated TOTP secret and otpauth URI.
type TwoFactorSetupResponse struct {
	Secret     string `json:"secret"`
	OtpAuthURI string `json:"otpAuthUri"`
	Enabled    bool   `json:"enabled"`
}

// TwoFactorService manages RFC 6238 TOTP secrets and verification per user.
type TwoFactorService struct {
	store  *postgres.Store
	issuer string
}

func NewTwoFactorService(store *postgres.Store, issuer string) *TwoFactorService {
	if issuer == "" {
		issuer = "Fineract"
	}
	return &TwoFactorService{store: store, issuer: issuer}
}

func (s *TwoFactorService) Setup(ctx context.Context, userID int64, username string) (*TwoFactorSetupResponse, error) {
	secret, err := security.GenerateTOTPSecret()
	if err != nil {
		return nil, err
	}
	if err := s.store.Query.UpsertUserTwoFactor(ctx, postgres.UpsertUserTwoFactorParams{
		UserID: userID,
		Secret: secret,
	}); err != nil {
		return nil, err
	}
	uri := fmt.Sprintf("otpauth://totp/%s:%s?secret=%s&issuer=%s&digits=6&period=30", s.issuer, username, secret, s.issuer)
	return &TwoFactorSetupResponse{
		Secret:     secret,
		OtpAuthURI: uri,
		Enabled:    false,
	}, nil
}

func (s *TwoFactorService) VerifyAndEnable(ctx context.Context, userID int64, code string) error {
	row, err := s.store.Query.GetUserTwoFactor(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return &core.ResourceNotFoundException{
				GlobalisationMessageCode: "error.msg.twofactor.not.configured",
				DefaultUserMessage:       "Two-factor authentication is not configured for this user.",
			}
		}
		return err
	}
	if !security.VerifyTOTP(row.Secret, code, time.Now().UTC(), 1) {
		return &core.PlatformApiDataValidationException{
			Errors: []core.ApiParameterError{
				core.ParameterError("validation.msg.twofactor.invalid.code", "Invalid two-factor verification code.", "code"),
			},
		}
	}
	return s.store.Query.EnableUserTwoFactor(ctx, userID)
}

func (s *TwoFactorService) Disable(ctx context.Context, userID int64) error {
	return s.store.Query.DeleteUserTwoFactor(ctx, userID)
}

// VerifyIfEnabled returns (twoFactorEnabled, err). If 2FA is enabled for userID, totpCode must be valid.
func (s *TwoFactorService) VerifyIfEnabled(ctx context.Context, userID int64, totpCode string) (bool, error) {
	row, err := s.store.Query.GetUserTwoFactor(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	if !row.Enabled {
		return false, nil
	}
	if !security.VerifyTOTP(row.Secret, totpCode, time.Now().UTC(), 1) {
		return true, &core.UnAuthenticatedUserException{}
	}
	return true, nil
}

// RefreshTokenService manages opaque SHA-256-hashed refresh tokens with rotation on use.
type RefreshTokenService struct {
	store *postgres.Store
	ttl   time.Duration
}

func NewRefreshTokenService(store *postgres.Store, ttl time.Duration) *RefreshTokenService {
	if ttl <= 0 {
		ttl = 7 * 24 * time.Hour
	}
	return &RefreshTokenService{store: store, ttl: ttl}
}

func HashRefreshToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func (s *RefreshTokenService) Issue(ctx context.Context, userID int64) (string, time.Time, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", time.Time{}, err
	}
	raw := base64.RawURLEncoding.EncodeToString(b)
	expires := time.Now().UTC().Add(s.ttl)
	if _, err := s.store.Query.CreateRefreshToken(ctx, postgres.CreateRefreshTokenParams{
		UserID:    userID,
		TokenHash: HashRefreshToken(raw),
		ExpiresAt: pgtype.Timestamptz{Time: expires, Valid: true},
	}); err != nil {
		return "", time.Time{}, err
	}
	return raw, expires, nil
}

// Rotate atomically revokes rawToken and issues a new one for the same user.
func (s *RefreshTokenService) Rotate(ctx context.Context, rawToken string) (int64, string, time.Time, error) {
	hash := HashRefreshToken(rawToken)
	rec, err := s.store.Query.GetRefreshTokenByHash(ctx, hash)
	if err != nil {
		return 0, "", time.Time{}, &core.UnAuthenticatedUserException{}
	}
	if rec.RevokedAt.Valid || !rec.ExpiresAt.Valid || time.Now().UTC().After(rec.ExpiresAt.Time) {
		return 0, "", time.Time{}, &core.UnAuthenticatedUserException{}
	}
	n, err := s.store.Query.RevokeRefreshToken(ctx, hash)
	if err != nil {
		return 0, "", time.Time{}, err
	}
	if n == 0 {
		return 0, "", time.Time{}, &core.UnAuthenticatedUserException{}
	}
	newRaw, expires, err := s.Issue(ctx, rec.UserID)
	if err != nil {
		return 0, "", time.Time{}, err
	}
	return rec.UserID, newRaw, expires, nil
}

func (s *RefreshTokenService) Revoke(ctx context.Context, rawToken string) error {
	_, err := s.store.Query.RevokeRefreshToken(ctx, HashRefreshToken(rawToken))
	return err
}

func (s *RefreshTokenService) RevokeAllForUser(ctx context.Context, userID int64) error {
	return s.store.Query.RevokeAllUserRefreshTokens(ctx, userID)
}
