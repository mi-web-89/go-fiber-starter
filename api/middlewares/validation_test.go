package middlewares_test

import (
	"encoding/json"
	"go-fiber-starter/api/middlewares"
	"go-fiber-starter/modules/auth"
	"go-fiber-starter/modules/users"
	"go-fiber-starter/pkg/dtos"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"
)

func newValidationTestApp[T any]() *fiber.App {
	app := fiber.New()
	app.Post("/test", middlewares.ValidateBody[T](), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})
	return app
}

func postValidationRequest(t *testing.T, app *fiber.App, contentType, body string) (int, dtos.Response[[]string]) {
	t.Helper()

	req := httptest.NewRequest(http.MethodPost, "/test", strings.NewReader(body))
	req.Header.Set("Content-Type", contentType)

	resp, err := app.Test(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	var result dtos.Response[[]string]
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&result))

	return resp.StatusCode, result
}

func TestValidateBodyLoginUsesJSONFieldNames(t *testing.T) {
	app := newValidationTestApp[auth.LoginRequest]()

	status, result := postValidationRequest(t, app, "application/json", `{"email":"not-an-email"}`)

	require.Equal(t, fiber.StatusUnprocessableEntity, status)
	require.Equal(t, []string{"the email is invalid", "password is required"}, result.Data)
}

func TestValidateBodyRegisterUsesJSONFieldNames(t *testing.T) {
	app := newValidationTestApp[auth.RegisterRequest]()

	status, result := postValidationRequest(
		t,
		app,
		"application/json",
		`{"username":"user","email":"user@example.com","password":"Aa1!aaaa","address":"addr"}`,
	)

	require.Equal(t, fiber.StatusUnprocessableEntity, status)
	require.Equal(
		t,
		[]string{"province_id is required", "city_id is required", "district_id is required"},
		result.Data,
	)
}

func TestValidateBodyEditProfileUsesFormFieldNames(t *testing.T) {
	app := newValidationTestApp[users.EditProfileRequest]()

	status, result := postValidationRequest(
		t,
		app,
		"application/x-www-form-urlencoded",
		"username=&email=not-an-email&address=",
	)

	require.Equal(t, fiber.StatusUnprocessableEntity, status)
	require.Equal(t, []string{"username is required", "the email is invalid", "address is required"}, result.Data)
}

func TestValidateBodyMalformedBodyReturns400AndSkipsHandler(t *testing.T) {
	handlerCalled := false
	app := fiber.New()
	app.Post("/test", middlewares.ValidateBody[auth.LoginRequest](), func(c fiber.Ctx) error {
		handlerCalled = true
		return c.SendStatus(fiber.StatusOK)
	})

	req := httptest.NewRequest(http.MethodPost, "/test", strings.NewReader(`{"email":`))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	var result dtos.Response[any]
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&result))
	require.Equal(t, fiber.StatusBadRequest, resp.StatusCode)
	require.Equal(t, "invalid request body", result.Message)
	require.False(t, handlerCalled)
}

func TestValidateBodyInvalidBodyReturns422AndSkipsHandler(t *testing.T) {
	handlerCalled := false
	app := fiber.New()
	app.Post("/test", middlewares.ValidateBody[auth.LoginRequest](), func(c fiber.Ctx) error {
		handlerCalled = true
		return c.SendStatus(fiber.StatusOK)
	})

	req := httptest.NewRequest(http.MethodPost, "/test", strings.NewReader(`{"email":"not-an-email"}`))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	var result dtos.Response[[]string]
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&result))
	require.Equal(t, fiber.StatusUnprocessableEntity, resp.StatusCode)
	require.Equal(t, "validation failed", result.Message)
	require.False(t, handlerCalled)
}

func TestValidateBodyPassesValidatedBodyToHandler(t *testing.T) {
	app := fiber.New()
	app.Post("/test", middlewares.ValidateBody[auth.LoginRequest](), func(c fiber.Ctx) error {
		req, ok := middlewares.GetValidatedBody[auth.LoginRequest](c)
		if !ok {
			return c.Status(fiber.StatusInternalServerError).SendString("validated body missing")
		}

		return c.SendString(req.Email + ":" + req.Password)
	})

	req := httptest.NewRequest(
		http.MethodPost,
		"/test",
		strings.NewReader(`{"email":"user@example.com","password":"secret"}`),
	)
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equal(t, fiber.StatusOK, resp.StatusCode)
	require.Equal(t, "user@example.com:secret", string(body))
}
