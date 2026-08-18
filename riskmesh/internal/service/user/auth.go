package user

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"strings"
	"time"
)

const accessTokenTTL = 24 * time.Hour

type AccessTokenClaims struct {
	UserID    string    `json:"userId"`
	IssuedAt  time.Time `json:"issuedAt"`
	ExpiresAt time.Time `json:"expiresAt"`
}

func SignAccessToken(secret, userID string, now time.Time) (string, time.Time, error) {
	now = now.UTC()
	claims := AccessTokenClaims{UserID: userID, IssuedAt: now, ExpiresAt: now.Add(accessTokenTTL)}
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", time.Time{}, err
	}
	encoded := base64.RawURLEncoding.EncodeToString(payload)
	signature := tokenSignature(secret, encoded)
	return "rm1." + encoded + "." + signature, claims.ExpiresAt, nil
}

func ParseAccessToken(secret, token string, now time.Time) (AccessTokenClaims, error) {
	parts := strings.Split(strings.TrimSpace(token), ".")
	if len(parts) != 3 || parts[0] != "rm1" || parts[1] == "" || parts[2] == "" {
		return AccessTokenClaims{}, ErrInvalidToken
	}
	expected := tokenSignature(secret, parts[1])
	if !hmac.Equal([]byte(expected), []byte(parts[2])) {
		return AccessTokenClaims{}, ErrInvalidToken
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return AccessTokenClaims{}, ErrInvalidToken
	}
	var claims AccessTokenClaims
	if err := json.Unmarshal(payload, &claims); err != nil || claims.UserID == "" {
		return AccessTokenClaims{}, ErrInvalidToken
	}
	now = now.UTC()
	if claims.ExpiresAt.IsZero() || !now.Before(claims.ExpiresAt) {
		return AccessTokenClaims{}, ErrInvalidToken
	}
	return claims, nil
}

func tokenSignature(secret, encodedPayload string) string {
	digest := hmac.New(sha256.New, []byte(secret))
	_, _ = digest.Write([]byte(encodedPayload))
	return base64.RawURLEncoding.EncodeToString(digest.Sum(nil))
}
