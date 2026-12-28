package middlewares

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/require"
)

func TestRateLimiterWithCustomMessage(t *testing.T) {
	const maxRequests = 2
	const message = "request limit reached"

	testRateLimiter(t, RateLimiter(RateLimiterOptions{
		MaxLimit:   maxRequests,
		Expiration: time.Minute,
		Message:    message,
	}), maxRequests, message)
}

func TestRateLimiterUsesDefaultMessageWhenOmittedOrEmpty(t *testing.T) {
	const maxRequests = 2
	const message = "too many requests, please try again later"

	testRateLimiter(t, RateLimiter(RateLimiterOptions{
		MaxLimit: maxRequests,
	}), maxRequests, message)
	testRateLimiter(t, RateLimiter(RateLimiterOptions{
		MaxLimit: maxRequests,
		Message:  "",
	}), maxRequests, message)
}

func TestRateLimiterUsesDefaultMaxWhenNonPositive(t *testing.T) {
	const message = "too many requests, please try again later"

	testRateLimiter(t, RateLimiter(RateLimiterOptions{}), 10, message)
}

func TestRateLimiterUsesCustomExpiration(t *testing.T) {
	app := fiber.New()
	app.Post("/limited", RateLimiter(RateLimiterOptions{
		MaxLimit:   1,
		Expiration: time.Second,
	}), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	sendRequest := func() *http.Response {
		req := httptest.NewRequest(http.MethodPost, "/limited", nil)
		resp, err := app.Test(req)
		require.NoError(t, err)
		return resp
	}

	firstResponse := sendRequest()
	require.Equal(t, fiber.StatusOK, firstResponse.StatusCode)
	firstResponse.Body.Close()

	limitedResponse := sendRequest()
	require.Equal(t, fiber.StatusTooManyRequests, limitedResponse.StatusCode)
	limitedResponse.Body.Close()

	time.Sleep(time.Second + 100*time.Millisecond)

	afterExpirationResponse := sendRequest()
	defer afterExpirationResponse.Body.Close()
	require.Equal(t, fiber.StatusOK, afterExpirationResponse.StatusCode)
}

func testRateLimiter(t *testing.T, rateLimiter fiber.Handler, maxRequests int, message string) {
	t.Helper()

	app := fiber.New()
	app.Post("/limited", rateLimiter, func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	for i := 0; i < maxRequests; i++ {
		req := httptest.NewRequest(http.MethodPost, "/limited", nil)
		resp, err := app.Test(req)
		require.NoError(t, err)
		require.Equal(t, fiber.StatusOK, resp.StatusCode)
		resp.Body.Close()
	}

	req := httptest.NewRequest(http.MethodPost, "/limited", nil)
	resp, err := app.Test(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, fiber.StatusTooManyRequests, resp.StatusCode)

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Contains(t, string(body), message)
}

func TestRateLimiterConfigInitSkipsWhenNextReturnsTrue(t *testing.T) {
	app := fiber.New()
	app.Use((&RateLimiterConfig{
		MaxLimit: 1,
		Next: func(c fiber.Ctx) bool {
			return c.Path() == "/health"
		},
	}).Init())

	app.Get("/health", func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})
	app.Get("/limited", func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	for i := 0; i < 2; i++ {
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/health", nil))
		require.NoError(t, err)
		require.Equal(t, fiber.StatusOK, resp.StatusCode)
		resp.Body.Close()
	}

	firstResp, err := app.Test(httptest.NewRequest(http.MethodGet, "/limited", nil))
	require.NoError(t, err)
	require.Equal(t, fiber.StatusOK, firstResp.StatusCode)
	firstResp.Body.Close()

	limitedResp, err := app.Test(httptest.NewRequest(http.MethodGet, "/limited", nil))
	require.NoError(t, err)
	defer limitedResp.Body.Close()
	require.Equal(t, fiber.StatusTooManyRequests, limitedResp.StatusCode)
}

func TestRateLimiterConfigInitUsesCustomKeyGenerator(t *testing.T) {
	app := fiber.New()
	app.Use((&RateLimiterConfig{
		MaxLimit: 1,
		KeyGenerator: func(c fiber.Ctx) string {
			return c.IP() + "|" + c.Path()
		},
	}).Init())

	app.Get("/a", func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})
	app.Get("/b", func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusOK)
	})

	send := func(path string) int {
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, path, nil))
		require.NoError(t, err)
		defer resp.Body.Close()
		return resp.StatusCode
	}

	require.Equal(t, fiber.StatusOK, send("/a"))
	require.Equal(t, fiber.StatusTooManyRequests, send("/a"))
	require.Equal(t, fiber.StatusOK, send("/b"))
}
