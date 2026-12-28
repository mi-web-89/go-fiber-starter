package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"go-fiber-starter/api/middlewares"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"
)

func okHandler(c fiber.Ctx) error {
	return c.SendStatus(fiber.StatusOK)
}

func testStatus(t *testing.T, app *fiber.App, method, target string) int {
	t.Helper()

	resp, err := app.Test(httptest.NewRequest(method, target, nil))
	require.NoError(t, err)
	defer resp.Body.Close()

	return resp.StatusCode
}

func TestDefaultRateLimiterSkipsExplicitRoutesAndSeparatesEndpointQuotas(t *testing.T) {
	explicitLimits := map[string]middlewares.RateLimiterConfig{
		middlewares.RateLimitRouteKey(fiber.MethodPost, "/explicit"): {
			MaxLimit: 20,
		},
	}

	app := fiber.New()
	app.Use(middlewares.DefaultRateLimiter(explicitLimits))

	app.Get("/default-a", okHandler)
	app.Get("/default-b", okHandler)
	app.Post("/explicit",
		middlewares.ExplicitRateLimiter(explicitLimits, fiber.MethodPost, "/explicit"),
		okHandler,
	)

	for i := 0; i < 10; i++ {
		require.Equal(t, fiber.StatusOK, testStatus(t, app, http.MethodGet, "/default-a"))
	}
	require.Equal(t, fiber.StatusTooManyRequests, testStatus(t, app, http.MethodGet, "/default-a"))
	require.Equal(t, fiber.StatusOK, testStatus(t, app, http.MethodGet, "/default-b"))

	for i := 0; i < 11; i++ {
		require.Equal(t, fiber.StatusOK, testStatus(t, app, http.MethodPost, "/explicit"))
	}
}

func TestDefaultRateLimiterSkipsUnmatchedRoutes(t *testing.T) {
	app := fiber.New()
	app.Use(middlewares.DefaultRateLimiter(nil))
	app.Get("/exists", okHandler)

	for i := 0; i < 15; i++ {
		require.Equal(t, fiber.StatusNotFound, testStatus(t, app, http.MethodGet, "/missing"))
	}
	for i := 0; i < 15; i++ {
		require.Equal(t, fiber.StatusMethodNotAllowed, testStatus(t, app, http.MethodPost, "/exists"))
	}
}

func TestDefaultRateLimiterCountsFailedRequests(t *testing.T) {
	app := fiber.New()
	app.Use(middlewares.DefaultRateLimiter(nil))
	app.Post("/fail", func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusBadRequest)
	})

	for i := 0; i < 10; i++ {
		require.Equal(t, fiber.StatusBadRequest, testStatus(t, app, http.MethodPost, "/fail"))
	}
	require.Equal(t, fiber.StatusTooManyRequests, testStatus(t, app, http.MethodPost, "/fail"))
}
