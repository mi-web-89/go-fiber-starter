package api

import (
	"strings"
	"time"

	"go-fiber-starter/api/handlers"
	"go-fiber-starter/api/middlewares"
	"go-fiber-starter/modules/auth"
	"go-fiber-starter/modules/users"
	"go-fiber-starter/pkg/constant"
	"go-fiber-starter/pkg/dtos"
	"go-fiber-starter/pkg/fileupload"
	"go-fiber-starter/pkg/utils"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/gofiber/fiber/v3/middleware/helmet"
	"github.com/gofiber/fiber/v3/middleware/limiter"

	zapMiddleware "github.com/gofiber/contrib/v3/zap"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func NewApp(repository *gorm.DB, cld *cloudinary.Cloudinary, jwtConfig middlewares.JWTConfig, logger *zap.Logger) *fiber.App {
	var (
		app      = fiber.New()
		uploader = fileupload.InitUploader(cld)

		authService = auth.New(repository)
		userService = users.New(repository)

		authHandler  = handlers.NewAuth(authService, jwtConfig, logger)
		usersHandler = handlers.NewUsers(userService, uploader)
	)

	logMiddleware := middlewares.LoggerConfig{Config: zapMiddleware.Config{
		Logger: logger,
	}}

	jwtMiddleware := jwtConfig.Init()

	app.Use(logMiddleware.Init())
	app.Use(helmet.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: allowedOrigins(),
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Accept", "Authorization"},
	}))

	loginLimiter := limiter.New(limiter.Config{
		Max:        5,
		Expiration: time.Minute,
		LimitReached: func(c fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(dtos.Response[any]{
				Status:  "failed",
				Message: "too many login attempts, please try again later",
			})
		},
	})

	authRoutes := app.Group("/api/v1/auth")

	authRoutes.Post("/register", middlewares.ValidateBody(&auth.RegisterRequest{}), authHandler.Register)
	authRoutes.Post("/login", loginLimiter, middlewares.ValidateBody(&auth.LoginRequest{}), authHandler.Login)

	userRoutes := app.Group("/api/v1", jwtMiddleware, middlewares.VerifyToken())

	userRoutes.Get("/profile", usersHandler.GetProfile)
	userRoutes.Patch("/profile/edit", middlewares.ValidateBody(&users.EditProfileRequest{}), usersHandler.EditProfile)

	return app
}

func allowedOrigins() []string {
	raw := utils.GetConfig(constant.CORS_ALLOWED_ORIGINS)
	origins := make([]string, 0)

	for _, origin := range strings.Split(raw, ",") {
		origin = strings.TrimSpace(origin)
		if origin != "" {
			origins = append(origins, origin)
		}
	}

	if len(origins) == 0 {
		return []string{"http://localhost:3000"}
	}

	return origins
}
