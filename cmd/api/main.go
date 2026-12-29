package main

import (
	"context"
	"errors"
	"fmt"
	"go-fiber-starter/api"
	"go-fiber-starter/api/middlewares"
	"go-fiber-starter/db/drivers"
	"go-fiber-starter/pkg/constant"
	"go-fiber-starter/pkg/fileupload"
	appjwt "go-fiber-starter/pkg/jwt"
	"go-fiber-starter/pkg/utils"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"go.uber.org/zap"
)

func main() {
	os.Exit(run())
}

func run() int {
	if err := validateConfig(); err != nil {
		log.Printf("invalid configuration: %v\n", err)
		return 1
	}

	dbConfig := drivers.DBConfig{
		Username: utils.GetConfig(constant.DB_USERNAME),
		Password: utils.GetConfig(constant.DB_PASSWORD),
		Database: utils.GetConfig(constant.DB_NAME),
		Host:     utils.GetConfig(constant.DB_HOST),
		Port:     utils.GetConfig(constant.DB_PORT),
	}

	cloudinaryConfig := fileupload.CloudinaryConfig{
		CloudinaryURL: utils.GetConfig(constant.CLOUDINARY_URL),
	}

	expireDuration, err := strconv.Atoi(utils.GetConfig(constant.JWT_EXPIRE_DURATION))

	if err != nil {
		log.Fatalf("error when parsing expire duration: %v\n", err)
	}

	jwtConfig := appjwt.Config{
		SecretKey:       utils.GetConfig(constant.JWT_SECRET_KEY),
		ExpiresDuration: expireDuration,
	}

	corsConfig := middlewares.CORSConfig{
		AllowedOrigins: utils.GetConfigList(constant.CORS_ALLOWED_ORIGINS),
	}

	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("failed to initialize logger: %v\n", err)
	}
	zap.ReplaceGlobals(logger)
	defer func() {
		_ = logger.Sync()
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cloudinary := cloudinaryConfig.InitCloudinary()
	repository := dbConfig.InitDB()
	drivers.MigrateDB(repository)

	app := api.NewApp(api.AppConfig{
		Repository: repository,
		Cloudinary: cloudinary,
		JWTConfig:  jwtConfig,
		CORSConfig: corsConfig,
		Logger:     logger,
	})

	appPort := fmt.Sprintf(":%s", utils.GetConfig(constant.PORT))

	serverErr := make(chan error, 1)

	go func() {
		log.Printf("Server starting on port %s...\n", appPort)
		serverErr <- app.Listen(appPort)
	}()

	exitCode := 0

	select {
	case <-ctx.Done():
		log.Println("Shutdown signal received, starting graceful cleanup...")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := app.ShutdownWithContext(shutdownCtx); err != nil {
			log.Printf("Server forced to shutdown: %v", err)
			exitCode = 1
		}
	case err := <-serverErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("failed to start server: %v\n", err)
			exitCode = 1
		}
	}

	if err := drivers.CloseDB(repository); err != nil {
		log.Printf("error occurred when database closed: %v", err)
		exitCode = 1
	}

	log.Println("Server gracefully stopped")

	return exitCode
}

func validateConfig() error {
	requiredKeys := []string{
		constant.PORT,
		constant.DB_HOST,
		constant.DB_PORT,
		constant.DB_USERNAME,
		constant.DB_PASSWORD,
		constant.DB_NAME,
		constant.JWT_SECRET_KEY,
		constant.JWT_EXPIRE_DURATION,
		constant.CLOUDINARY_URL,
		constant.CORS_ALLOWED_ORIGINS,
	}

	for _, key := range requiredKeys {
		if strings.TrimSpace(utils.GetConfig(key)) == "" {
			return fmt.Errorf("%s is required", key)
		}
	}

	if len(utils.GetConfig(constant.JWT_SECRET_KEY)) < 32 {
		return errors.New("JWT_SECRET_KEY must be at least 32 characters")
	}

	if len(utils.GetConfigList(constant.CORS_ALLOWED_ORIGINS)) == 0 {
		return errors.New("CORS_ALLOWED_ORIGINS must contain at least one origin")
	}

	port, err := strconv.Atoi(utils.GetConfig(constant.PORT))
	if err != nil || port < 1 || port > 65535 {
		return errors.New("PORT must be a valid port number (1-65535)")
	}

	dbPort, err := strconv.Atoi(utils.GetConfig(constant.DB_PORT))
	if err != nil || dbPort < 1 || dbPort > 65535 {
		return errors.New("DB_PORT must be a valid port number (1-65535)")
	}

	expireDuration, err := strconv.Atoi(utils.GetConfig(constant.JWT_EXPIRE_DURATION))
	if err != nil || expireDuration <= 0 {
		return errors.New("JWT_EXPIRE_DURATION must be a positive integer (minutes)")
	}

	return nil
}
