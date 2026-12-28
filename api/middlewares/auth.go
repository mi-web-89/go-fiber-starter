package middlewares

import (
	"errors"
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
		return c.Status(fiber.StatusBadRequest).
			JSON(fiber.Map{"status": "error", "message": "Missing or malformed JWT", "data": nil})
	}
	return c.Status(fiber.StatusUnauthorized).
		JSON(fiber.Map{"status": "error", "message": "Invalid or expired JWT", "data": nil})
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
			return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
				"message": "invalid token",
			})
		}

		c.Locals("userData", userData)

		return c.Next()
	}
}

func VerifyAdmin() fiber.Handler {
	return func(c fiber.Ctx) error {
		user, err := GetUser(c)

		if err != nil {
			return c.Status(http.StatusUnauthorized).JSON(fiber.Map{
				"message": "invalid token",
			})
		}

		if user.Role != models.Admin {
			return c.Status(http.StatusForbidden).JSON(fiber.Map{
				"message": "access denied",
			})
		}

		return c.Next()
	}
}
