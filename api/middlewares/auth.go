package middlewares

import (
	"errors"
	"go-fiber-starter/api/helpers"
	"go-fiber-starter/db/models"
	appjwt "go-fiber-starter/pkg/jwt"
	"net/http"

	jwtware "github.com/gofiber/contrib/v3/jwt"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/extractors"
)

func JWTAuth(cfg appjwt.Config) fiber.Handler {
	return jwtware.New(jwtware.Config{
		SigningKey:   jwtware.SigningKey{Key: []byte(cfg.SecretKey)},
		ErrorHandler: jwtError,
		Claims:       &appjwt.Claims{},
		Extractor:    extractors.FromAuthHeader("Bearer"),
	})
}

func jwtError(c fiber.Ctx, err error) error {
	if err.Error() == "Missing or malformed JWT" {
		return helpers.ResError(c, fiber.StatusBadRequest, "Missing or malformed JWT")
	}
	return helpers.ResError(c, fiber.StatusUnauthorized, "Invalid or expired JWT")
}

func GetUser(c fiber.Ctx) (*appjwt.Claims, error) {
	token := jwtware.FromContext(c)
	if token == nil {
		return nil, errors.New("invalid token")
	}

	claims, ok := token.Claims.(*appjwt.Claims)
	if !ok {
		return nil, errors.New("invalid claims")
	}

	return claims, nil
}

func GetUserID(c fiber.Ctx) (int, error) {
	claim, err := GetUser(c)

	if err != nil {
		return 0, errors.New("invalid token")
	}

	return claim.ID, nil
}

func VerifyToken() fiber.Handler {
	return func(c fiber.Ctx) error {
		userData, err := GetUser(c)
		if userData == nil || err != nil {
			return helpers.ResError(c, http.StatusUnauthorized, "invalid token")
		}

		c.Locals("userData", userData)

		return c.Next()
	}
}

func VerifyAdmin() fiber.Handler {
	return func(c fiber.Ctx) error {
		user, err := GetUser(c)

		if err != nil {
			return helpers.ResError(c, http.StatusUnauthorized, "invalid token")
		}

		if user.Role != models.Admin {
			return helpers.ResError(c, http.StatusForbidden, "access denied")
		}

		return c.Next()
	}
}
