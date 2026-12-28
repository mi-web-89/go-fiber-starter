package jwt

import (
	"time"

	"go-fiber-starter/db/models"

	jwtlib "github.com/golang-jwt/jwt/v5"
)

type Config struct {
	SecretKey       string
	ExpiresDuration int
}

type Claims struct {
	ID   int         `json:"id"`
	Role models.Role `json:"role"`
	jwtlib.RegisteredClaims
}

func (c Config) GenerateToken(userID int, role models.Role) (string, error) {
	now := time.Now().UTC()
	claims := &Claims{
		ID:   userID,
		Role: role,
		RegisteredClaims: jwtlib.RegisteredClaims{
			ExpiresAt: jwtlib.NewNumericDate(now.Add(time.Duration(c.ExpiresDuration) * time.Minute)),
			IssuedAt:  jwtlib.NewNumericDate(now),
		},
	}

	token := jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, claims)

	return token.SignedString([]byte(c.SecretKey))
}
