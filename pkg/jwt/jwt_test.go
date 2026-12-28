package jwt

import (
	"testing"
	"time"

	"go-fiber-starter/db/models"

	jwtlib "github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/require"
)

const testSecret = "12345678901234567890123456789012"

func parseToken(t *testing.T, tokenString string, secret string) (*Claims, error) {
	t.Helper()

	claims := &Claims{}
	_, err := jwtlib.ParseWithClaims(tokenString, claims, func(token *jwtlib.Token) (any, error) {
		return []byte(secret), nil
	})

	return claims, err
}

func TestConfigGenerateToken(t *testing.T) {
	cfg := Config{SecretKey: testSecret, ExpiresDuration: 60}

	token, err := cfg.GenerateToken(42, models.Admin)
	require.NoError(t, err)
	require.NotEmpty(t, token)

	claims, err := parseToken(t, token, testSecret)
	require.NoError(t, err)
	require.Equal(t, 42, claims.ID)
	require.Equal(t, models.Admin, claims.Role)
	require.NotNil(t, claims.ExpiresAt)
	require.NotNil(t, claims.IssuedAt)
	require.WithinDuration(t, time.Now().Add(time.Hour), claims.ExpiresAt.Time, 5*time.Second)
}

func TestConfigGenerateTokenWrongSecretFailsVerification(t *testing.T) {
	cfg := Config{SecretKey: testSecret, ExpiresDuration: 60}

	token, err := cfg.GenerateToken(42, models.Enduser)
	require.NoError(t, err)

	_, err = parseToken(t, token, "another-secret-that-is-at-least-32-bytes-long")
	require.Error(t, err)
}

func TestConfigGenerateTokenExpiredFailsVerification(t *testing.T) {
	cfg := Config{SecretKey: testSecret, ExpiresDuration: -1}

	token, err := cfg.GenerateToken(42, models.Enduser)
	require.NoError(t, err)

	_, err = parseToken(t, token, testSecret)
	require.ErrorIs(t, err, jwtlib.ErrTokenExpired)
}
