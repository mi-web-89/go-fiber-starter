package middlewares_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"go-fiber-starter/api/middlewares"
	"go-fiber-starter/db/models"
	"go-fiber-starter/pkg/dtos"
	appjwt "go-fiber-starter/pkg/jwt"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"
)

func testAuthJWTConfig() appjwt.Config {
	return appjwt.Config{
		SecretKey:       "test-secret-key-at-least-32-bytes-long",
		ExpiresDuration: 60,
	}
}

func decodeErrorResponse(t *testing.T, resp *http.Response) dtos.Response[any] {
	t.Helper()

	var result dtos.Response[any]
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&result))
	require.Equal(t, "failed", result.Status)
	return result
}

func TestJWTAuthMissingTokenReturnsJSONError(t *testing.T) {
	app := fiber.New()
	app.Get("/protected", middlewares.JWTAuth(testAuthJWTConfig()), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/protected", nil))
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)
	result := decodeErrorResponse(t, resp)
	require.Equal(t, "Invalid or expired JWT", result.Message)
}

func TestJWTAuthInvalidTokenReturnsJSONError(t *testing.T) {
	app := fiber.New()
	app.Get("/protected", middlewares.JWTAuth(testAuthJWTConfig()), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer invalid")
	resp, err := app.Test(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)
	result := decodeErrorResponse(t, resp)
	require.Equal(t, "Invalid or expired JWT", result.Message)
}

func TestVerifyTokenInvalidTokenReturnsJSONError(t *testing.T) {
	app := fiber.New()
	app.Get("/protected", middlewares.VerifyToken(), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/protected", nil))
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)
	result := decodeErrorResponse(t, resp)
	require.Equal(t, "invalid token", result.Message)
}

func TestVerifyAdminUnauthorizedReturnsJSONError(t *testing.T) {
	app := fiber.New()
	app.Get("/admin", middlewares.VerifyAdmin(), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/admin", nil))
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, fiber.StatusUnauthorized, resp.StatusCode)
	result := decodeErrorResponse(t, resp)
	require.Equal(t, "invalid token", result.Message)
}

func TestVerifyAdminForbiddenReturnsJSONError(t *testing.T) {
	cfg := testAuthJWTConfig()
	token, err := cfg.GenerateToken(1, models.Enduser)
	require.NoError(t, err)

	app := fiber.New()
	app.Get("/admin", middlewares.JWTAuth(cfg), middlewares.VerifyAdmin(), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/admin", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := app.Test(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, fiber.StatusForbidden, resp.StatusCode)
	result := decodeErrorResponse(t, resp)
	require.Equal(t, "access denied", result.Message)
}
