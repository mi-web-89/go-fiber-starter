package api

import (
	"go-fiber-starter/api/handlers"
	"go-fiber-starter/api/helpers"
	"go-fiber-starter/api/middlewares"
	"go-fiber-starter/modules/auth"
	"go-fiber-starter/modules/users"
	"go-fiber-starter/pkg/fileupload"
	appjwt "go-fiber-starter/pkg/jwt"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type AppConfig struct {
	Repository *gorm.DB
	Cloudinary *cloudinary.Cloudinary
	JWTConfig  appjwt.Config
	CORSConfig middlewares.CORSConfig
	Logger     *zap.Logger
}

func NewApp(config AppConfig) *fiber.App {
	app := fiber.New(fiber.Config{
		ErrorHandler: helpers.GlobalErrorHandler(config.Logger),
	})

	uploader := fileupload.InitUploader(config.Cloudinary)
	imageUploader := fileupload.NewImageUploader(uploader, fileupload.ImageConfig{
		MaxSizeBytes: fileupload.DefaultMaxImageSize,
	})

	authHandler := handlers.NewAuth(auth.New(config.Repository), config.JWTConfig, config.Logger)
	usersHandler := handlers.NewUsers(users.New(config.Repository, imageUploader, config.Logger), config.Logger)

	registerRoutes(app, routeDeps{
		authHandler:  authHandler,
		usersHandler: usersHandler,
		jwtConfig:    config.JWTConfig,
		corsConfig:   config.CORSConfig,
		logger:       config.Logger,
	})

	return app
}
