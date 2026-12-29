package handlers_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go-fiber-starter/api/handlers"
	"go-fiber-starter/api/middlewares"
	"go-fiber-starter/db/models"
	"go-fiber-starter/modules/auth"
	authmocks "go-fiber-starter/modules/auth/mocks"
	"go-fiber-starter/pkg/dtos"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func newLoginTestApp(handler handlers.Auth, withValidation bool) *fiber.App {
	app := fiber.New()
	if withValidation {
		app.Post("/login", middlewares.ValidateBody[auth.LoginRequest](), handler.Login)
	} else {
		app.Post("/login", handler.Login)
	}
	return app
}

func newRegisterTestApp(handler handlers.Auth, withValidation bool) *fiber.App {
	app := fiber.New()
	if withValidation {
		app.Post("/register", middlewares.ValidateBody[auth.RegisterRequest](), handler.Register)
	} else {
		app.Post("/register", handler.Register)
	}
	return app
}

func TestLoginInvalidBodyReturns422AndSkipsService(t *testing.T) {
	svc := authmocks.NewMockService(t)
	handler := handlers.NewAuth(svc, testJWTConfig(), zap.NewNop())
	app := newLoginTestApp(handler, true)

	req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"email":"not-an-email"}`))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, fiber.StatusUnprocessableEntity, resp.StatusCode)
	svc.AssertNumberOfCalls(t, "Login", 0)
}

func TestRegisterInvalidBodyReturns422AndSkipsService(t *testing.T) {
	svc := authmocks.NewMockService(t)
	handler := handlers.NewAuth(svc, testJWTConfig(), zap.NewNop())
	app := newRegisterTestApp(handler, true)

	req := httptest.NewRequest(
		http.MethodPost,
		"/register",
		strings.NewReader(`{"username":"user","email":"not-an-email","password":"weak"}`),
	)
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, fiber.StatusUnprocessableEntity, resp.StatusCode)
	svc.AssertNumberOfCalls(t, "Register", 0)
}

func TestLoginValidBodyCallsServiceOnce(t *testing.T) {
	svc := authmocks.NewMockService(t)
	svc.EXPECT().
		Login(mock.Anything, mock.MatchedBy(func(req *auth.LoginRequest) bool {
			return req.Email == "user@example.com" && req.Password == "secret"
		})).
		Return(models.User{ID: 9, Role: models.Enduser}, nil).
		Once()

	handler := handlers.NewAuth(svc, testJWTConfig(), zap.NewNop())
	app := newLoginTestApp(handler, true)

	req := httptest.NewRequest(
		http.MethodPost,
		"/login",
		strings.NewReader(`{"email":"user@example.com","password":"secret"}`),
	)
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	var result dtos.Response[string]
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&result))
	require.Equal(t, fiber.StatusOK, resp.StatusCode)
	require.Equal(t, "success", result.Status)
	require.NotEmpty(t, result.Data)
	svc.AssertNumberOfCalls(t, "Login", 1)
}

func TestRegisterValidBodyCallsServiceOnce(t *testing.T) {
	svc := authmocks.NewMockService(t)
	svc.EXPECT().
		Register(mock.Anything, mock.MatchedBy(func(req *auth.RegisterRequest) bool {
			return req.Username == "user" &&
				req.Email == "user@example.com" &&
				req.Address == "addr" &&
				req.ProvinceID == 1 &&
				req.CityID == 2 &&
				req.DistrictID == 3
		})).
		Return(models.User{ID: 7, Username: "user", Email: "user@example.com"}, nil).
		Once()

	handler := handlers.NewAuth(svc, testJWTConfig(), zap.NewNop())
	app := newRegisterTestApp(handler, true)

	req := httptest.NewRequest(
		http.MethodPost,
		"/register",
		strings.NewReader(`{"username":"user","email":"user@example.com","password":"Aa1!aaaa","address":"addr","province_id":1,"city_id":2,"district_id":3}`),
	)
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	var result dtos.Response[models.User]
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&result))
	require.Equal(t, fiber.StatusCreated, resp.StatusCode)
	require.Equal(t, uint(7), result.Data.ID)
	svc.AssertNumberOfCalls(t, "Register", 1)
}

func TestLoginWithoutValidationMiddlewareReturns500(t *testing.T) {
	svc := authmocks.NewMockService(t)
	handler := handlers.NewAuth(svc, testJWTConfig(), zap.NewNop())
	app := newLoginTestApp(handler, false)

	req := httptest.NewRequest(
		http.MethodPost,
		"/login",
		strings.NewReader(`{"email":"user@example.com","password":"secret"}`),
	)
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	var result dtos.Response[any]
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&result))
	require.Equal(t, fiber.StatusInternalServerError, resp.StatusCode)
	require.Equal(t, "internal server error", result.Message)
	svc.AssertNumberOfCalls(t, "Login", 0)
}

func TestRegisterWithoutValidationMiddlewareReturns500(t *testing.T) {
	svc := authmocks.NewMockService(t)
	handler := handlers.NewAuth(svc, testJWTConfig(), zap.NewNop())
	app := newRegisterTestApp(handler, false)

	req := httptest.NewRequest(
		http.MethodPost,
		"/register",
		strings.NewReader(`{"username":"user","email":"user@example.com","password":"Aa1!aaaa","address":"addr","province_id":1,"city_id":2,"district_id":3}`),
	)
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	var result dtos.Response[any]
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&result))
	require.Equal(t, fiber.StatusInternalServerError, resp.StatusCode)
	require.Equal(t, "internal server error", result.Message)
	svc.AssertNumberOfCalls(t, "Register", 0)
}
