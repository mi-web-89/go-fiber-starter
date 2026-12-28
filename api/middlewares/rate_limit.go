package middlewares

import (
	"time"

	"go-fiber-starter/pkg/dtos"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"
)

const (
	defaultRateLimitMax        = 10
	defaultRateLimitExpiration = time.Minute
	defaultRateLimitMessage    = "too many requests, please try again later"
)

type RateLimiterConfig struct {
	MaxLimit     int
	Expiration   time.Duration
	Message      string
	Next         func(fiber.Ctx) bool
	KeyGenerator func(fiber.Ctx) string
}

// RateLimiterOptions is kept as an alias for backward compatibility.
type RateLimiterOptions = RateLimiterConfig

func (c *RateLimiterConfig) Init() fiber.Handler {
	if c == nil {
		c = &RateLimiterConfig{}
	}

	maxLimit := c.MaxLimit
	if maxLimit <= 0 {
		maxLimit = defaultRateLimitMax
	}

	expiration := c.Expiration
	if expiration <= 0 {
		expiration = defaultRateLimitExpiration
	}

	limitMessage := c.Message
	if limitMessage == "" {
		limitMessage = defaultRateLimitMessage
	}

	return limiter.New(limiter.Config{
		Max:          maxLimit,
		Expiration:   expiration,
		Next:         c.Next,
		KeyGenerator: c.KeyGenerator,
		LimitReached: func(c fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(dtos.Response[any]{
				Status:  "failed",
				Message: limitMessage,
			})
		},
	})
}

func RateLimiter(options RateLimiterOptions) fiber.Handler {
	return options.Init()
}

func RateLimitRouteKey(method, path string) string {
	return method + " " + path
}

func ExplicitRateLimiter(
	explicitLimits map[string]RateLimiterConfig,
	method, path string,
) fiber.Handler {
	key := RateLimitRouteKey(method, path)

	options, ok := explicitLimits[key]
	if !ok {
		panic("rate limiter config not found for " + key)
	}

	return RateLimiter(options)
}

func DefaultRateLimiter(explicitLimits map[string]RateLimiterConfig) fiber.Handler {
	return (&RateLimiterConfig{
		Next: func(c fiber.Ctx) bool {
			endpoint := c.Endpoint()
			if endpoint == nil {
				return true
			}

			_, isExplicitlyLimited := explicitLimits[RateLimitRouteKey(endpoint.Method, endpoint.Path)]
			return isExplicitlyLimited
		},
		KeyGenerator: func(c fiber.Ctx) string {
			endpoint := c.Endpoint()
			if endpoint == nil {
				return c.IP()
			}

			return c.IP() + "|" + endpoint.Method + "|" + endpoint.Path
		},
	}).Init()
}
