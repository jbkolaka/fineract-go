package security

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/big"
	"strings"
	"time"

	"github.com/jbkolaka/fineract-go/fineract-common/core"
)

// JWK represents an RSA public key in RFC 7517 JSON Web Key format.
type JWK struct {
	Kty string `json:"kty"`
	Use string `json:"use,omitempty"`
	Alg string `json:"alg,omitempty"`
	Kid string `json:"kid"`
	N   string `json:"n"`
	E   string `json:"e"`
}

// JWKS represents a JSON Web Key Set served by identity-access for asymmetric verification.
type JWKS struct {
	Keys []JWK `json:"keys"`
}

// PublicJWK converts an RSA public key into a JWK entry.
func PublicJWK(kid string, pub *rsa.PublicKey) JWK {
	return JWK{
		Kty: "RSA",
		Use: "sig",
		Alg: "RS256",
		Kid: kid,
		N:   base64.RawURLEncoding.EncodeToString(pub.N.Bytes()),
		E:   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(pub.E)).Bytes()),
	}
}

// ToRSAPublicKey parses an RSA public key from a JWK entry.
func (k JWK) ToRSAPublicKey() (*rsa.PublicKey, error) {
	if k.Kty != "RSA" || k.N == "" || k.E == "" {
		return nil, errors.New("unsupported or incomplete JWK")
	}
	nb, err := base64.RawURLEncoding.DecodeString(k.N)
	if err != nil {
		return nil, err
	}
	eb, err := base64.RawURLEncoding.DecodeString(k.E)
	if err != nil {
		return nil, err
	}
	e := new(big.Int).SetBytes(eb).Int64()
	if e <= 1 {
		return nil, errors.New("invalid RSA exponent")
	}
	return &rsa.PublicKey{N: new(big.Int).SetBytes(nb), E: int(e)}, nil
}

// FindRSAKey looks up an RSA public key by key ID inside a JWKS.
func (s JWKS) FindRSAKey(kid string) (*rsa.PublicKey, error) {
	for _, k := range s.Keys {
		if k.Kid == kid {
			return k.ToRSAPublicKey()
		}
	}
	return nil, &core.UnAuthenticatedUserException{}
}

// SignRS256AccessToken signs an AccessTokenData JWT with RSA-SHA256 (RS256).
func SignRS256AccessToken(data AccessTokenData, priv *rsa.PrivateKey, kid string) (string, error) {
	if priv == nil {
		return "", errors.New("nil RSA private key")
	}
	headerMap := map[string]string{"alg": "RS256", "typ": "JWT"}
	if kid != "" {
		headerMap["kid"] = kid
	}
	header, err := json.Marshal(headerMap)
	if err != nil {
		return "", err
	}
	payload, err := json.Marshal(data)
	if err != nil {
		return "", err
	}
	enc := base64.RawURLEncoding
	unsigned := enc.EncodeToString(header) + "." + enc.EncodeToString(payload)
	sum := sha256.Sum256([]byte(unsigned))
	sig, err := rsa.SignPKCS1v15(rand.Reader, priv, crypto.SHA256, sum[:])
	if err != nil {
		return "", err
	}
	return unsigned + "." + enc.EncodeToString(sig), nil
}

// VerifyRS256AccessToken verifies an RS256-signed JWT using the provided RSA public key.
func VerifyRS256AccessToken(token string, pub *rsa.PublicKey) (*AccessTokenData, error) {
	if pub == nil {
		return nil, errors.New("nil RSA public key")
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, &core.UnAuthenticatedUserException{}
	}
	enc := base64.RawURLEncoding
	headerBytes, err := enc.DecodeString(parts[0])
	if err != nil {
		return nil, &core.UnAuthenticatedUserException{}
	}
	var header struct {
		Alg string `json:"alg"`
	}
	if err := json.Unmarshal(headerBytes, &header); err != nil || header.Alg != "RS256" {
		return nil, &core.UnAuthenticatedUserException{}
	}
	sig, err := enc.DecodeString(parts[2])
	if err != nil {
		return nil, &core.UnAuthenticatedUserException{}
	}
	sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if err := rsa.VerifyPKCS1v15(pub, crypto.SHA256, sum[:], sig); err != nil {
		return nil, &core.UnAuthenticatedUserException{}
	}
	payloadBytes, err := enc.DecodeString(parts[1])
	if err != nil {
		return nil, &core.UnAuthenticatedUserException{}
	}
	var data AccessTokenData
	if err := json.Unmarshal(payloadBytes, &data); err != nil {
		return nil, &core.UnAuthenticatedUserException{}
	}
	if !data.Authenticated {
		return nil, &core.UnAuthenticatedUserException{}
	}
	if data.ExpiresAt != 0 && time.Now().Unix() >= data.ExpiresAt {
		return nil, &core.UnAuthenticatedUserException{}
	}
	return &data, nil
}
