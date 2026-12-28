package api

import (
	"go-fiber-starter/api/handlers"
	"go-fiber-starter/api/middlewares"
	"go-fiber-starter/modules/auth"
	"go-fiber-starter/modules/users"
	"go-fiber-starter/pkg/fileupload"
	appjwt "go-fiber-starter/pkg/jwt"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/helmet"

	zapMiddleware "github.com/gofiber/contrib/v3/zap"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func NewApp(repository *gorm.DB, cld *cloudinary.Cloudinary, jwtConfig appjwt.Config, corsConfig middlewares.CORSConfig, logger *zap.Logger) *fiber.App {
	var (
		app      = fiber.New()
		uploader = fileupload.InitUploader(cld)

		authService = auth.New(repository)
		userService = users.New(repository)

		authHandler  = handlers.NewAuth(authService, jwtConfig, logger)
		usersHandler = handlers.NewUsers(userService, uploader)
	)

	explicitRateLimits := map[string]middlewares.RateLimiterConfig{
		middlewares.RateLimitRouteKey(fiber.MethodPost, "/api/v1/auth/login"): {
			MaxLimit: 5,
		},
		middlewares.RateLimitRouteKey(fiber.MethodGet, "/api/v1/profile"): {
			MaxLimit: 50,
		},
	}

	logMiddleware := middlewares.LoggerConfig{Config: zapMiddleware.Config{
		Logger: logger,
	}}

	jwtMiddleware := middlewares.JWTAuth(jwtConfig)

	app.Use(logMiddleware.Init())
	app.Use(helmet.New())
	app.Use(corsConfig.Init())
	app.Use(middlewares.DefaultRateLimiter(explicitRateLimits))

	authRoutes := app.Group("/api/v1/auth")
	authRoutes.Post("/register", middlewares.ValidateBody(&auth.RegisterRequest{}), authHandler.Register)
	authRoutes.Post("/login",
		middlewares.ExplicitRateLimiter(explicitRateLimits, fiber.MethodPost, "/api/v1/auth/login"),
		middlewares.ValidateBody(&auth.LoginRequest{}),
		authHandler.Login,
	)

	userRoutes := app.Group("/api/v1")
	userRoutes.Get("/profile",
		middlewares.ExplicitRateLimiter(explicitRateLimits, fiber.MethodGet, "/api/v1/profile"),
		jwtMiddleware,
		middlewares.VerifyToken(),
		usersHandler.GetProfile,
	)
	userRoutes.Patch("/profile/edit",
		middlewares.ValidateBody(&users.EditProfileRequest{}),
		jwtMiddleware,
		middlewares.VerifyToken(),
		usersHandler.EditProfile,
	)

	return app
}
