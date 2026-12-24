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
	"go-fiber-starter/pkg/utils"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"go.uber.org/zap"
)

func main() {
	os.Exit(run())
}

func run() int {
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

	jwtConfig := middlewares.JWTConfig{
		SecretKey:       utils.GetConfig(constant.JWT_SECRET_KEY),
		ExpiresDuration: expireDuration,
	}

	logger, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("failed to initialize logger: %v\n", err)
	}
	defer func() {
		_ = logger.Sync()
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cloudinary := cloudinaryConfig.InitCloudinary()
	repository := dbConfig.InitDB()
	drivers.MigrateDB(repository)

	app := api.NewApp(repository, cloudinary, jwtConfig, logger)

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
