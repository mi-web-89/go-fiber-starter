package helpers_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"go-fiber-starter/api/helpers"
	"go-fiber-starter/pkg/dtos"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func TestErrorHandlerReturnsJSONForNotFound(t *testing.T) {
	app := fiber.New(fiber.Config{
		ErrorHandler: helpers.GlobalErrorHandler(zap.NewNop()),
	})

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/missing", nil))
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, fiber.StatusNotFound, resp.StatusCode)
	require.Contains(t, resp.Header.Get(fiber.HeaderContentType), fiber.MIMEApplicationJSON)

	var result dtos.Response[any]
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&result))
	require.Equal(t, "failed", result.Status)
	require.Equal(t, "not found", result.Message)
}

func TestErrorHandlerReturnsJSONForMethodNotAllowed(t *testing.T) {
	app := fiber.New(fiber.Config{
		ErrorHandler: helpers.GlobalErrorHandler(zap.NewNop()),
	})
	app.Get("/only-get", func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	resp, err := app.Test(httptest.NewRequest(http.MethodPost, "/only-get", nil))
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, fiber.StatusMethodNotAllowed, resp.StatusCode)

	var result dtos.Response[any]
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&result))
	require.Equal(t, "failed", result.Status)
	require.Equal(t, "method not allowed", result.Message)
}

func TestErrorHandlerReturnsGenericMessageAndLogsInternalError(t *testing.T) {
	observedCore, logs := observer.New(zapcore.ErrorLevel)
	logger := zap.New(observedCore)

	app := fiber.New(fiber.Config{
		ErrorHandler: helpers.GlobalErrorHandler(logger),
	})
	app.Get("/boom", func(c fiber.Ctx) error {
		return errors.New("database connection lost")
	})

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/boom", nil))
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, fiber.StatusInternalServerError, resp.StatusCode)

	var result dtos.Response[any]
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&result))
	require.Equal(t, "failed", result.Status)
	require.Equal(t, "internal server error", result.Message)

	require.Equal(t, 1, logs.Len())
	require.Equal(t, "unhandled request error", logs.All()[0].Message)
	require.Equal(t, "database connection lost", logs.All()[0].ContextMap()["error"])
}

func TestErrorHandlerKeepsClientErrorMessageForFiber4xx(t *testing.T) {
	app := fiber.New(fiber.Config{
		ErrorHandler: helpers.GlobalErrorHandler(zap.NewNop()),
	})
	app.Get("/bad", func(c fiber.Ctx) error {
		return fiber.NewError(fiber.StatusBadRequest, "bad input")
	})

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/bad", nil))
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, fiber.StatusBadRequest, resp.StatusCode)

	var result dtos.Response[any]
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&result))
	require.Equal(t, "failed", result.Status)
	require.Equal(t, "bad input", result.Message)
}
