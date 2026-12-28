package api

import (
	"go-fiber-starter/api/handlers"
	"go-fiber-starter/api/middlewares"
	"go-fiber-starter/modules/auth"
	"go-fiber-starter/modules/users"
	"go-fiber-starter/pkg/fileupload"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/helmet"

	zapMiddleware "github.com/gofiber/contrib/v3/zap"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func rateLimitRouteKey(method, path string) string {
	return method + " " + path
}

func explicitRateLimiter(
	explicitLimits map[string]middlewares.RateLimiterConfig,
	method, path string,
) fiber.Handler {
	key := rateLimitRouteKey(method, path)

	options, ok := explicitLimits[key]
	if !ok {
		panic("rate limiter config not found for " + key)
	}

	return middlewares.RateLimiter(options)
}

func defaultRateLimiter(explicitLimits map[string]middlewares.RateLimiterConfig) fiber.Handler {
	return (&middlewares.RateLimiterConfig{
		Next: func(c fiber.Ctx) bool {
			endpoint := c.Endpoint()
			if endpoint == nil {
				return true
			}

			_, isExplicitlyLimited := explicitLimits[rateLimitRouteKey(endpoint.Method, endpoint.Path)]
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

func NewApp(repository *gorm.DB, cld *cloudinary.Cloudinary, jwtConfig middlewares.JWTConfig, corsConfig middlewares.CORSConfig, logger *zap.Logger) *fiber.App {
	var (
		app      = fiber.New()
		uploader = fileupload.InitUploader(cld)

		authService = auth.New(repository)
		userService = users.New(repository)

		authHandler  = handlers.NewAuth(authService, jwtConfig, logger)
		usersHandler = handlers.NewUsers(userService, uploader)
	)

	explicitRateLimits := map[string]middlewares.RateLimiterConfig{
		rateLimitRouteKey(fiber.MethodPost, "/api/v1/auth/login"): {
			MaxLimit: 5,
		},
		rateLimitRouteKey(fiber.MethodGet, "/api/v1/profile"): {
			MaxLimit: 10,
		},
	}

	logMiddleware := middlewares.LoggerConfig{Config: zapMiddleware.Config{
		Logger: logger,
	}}

	jwtMiddleware := jwtConfig.Init()

	app.Use(logMiddleware.Init())
	app.Use(helmet.New())
	app.Use(corsConfig.Init())
	app.Use(defaultRateLimiter(explicitRateLimits))

	authRoutes := app.Group("/api/v1/auth")
	authRoutes.Post("/register", middlewares.ValidateBody(&auth.RegisterRequest{}), authHandler.Register)
	authRoutes.Post("/login",
		explicitRateLimiter(explicitRateLimits, fiber.MethodPost, "/api/v1/auth/login"),
		middlewares.ValidateBody(&auth.LoginRequest{}),
		authHandler.Login,
	)

	userRoutes := app.Group("/api/v1", jwtMiddleware, middlewares.VerifyToken())
	userRoutes.Get("/profile",
		explicitRateLimiter(explicitRateLimits, fiber.MethodGet, "/api/v1/profile"),
		usersHandler.GetProfile,
	)
	userRoutes.Patch("/profile/edit", middlewares.ValidateBody(&users.EditProfileRequest{}), usersHandler.EditProfile)

	return app
}
