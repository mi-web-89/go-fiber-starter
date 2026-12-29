package handlers

import (
	"errors"
	"go-fiber-starter/api/helpers"
	"go-fiber-starter/api/middlewares"
	"go-fiber-starter/modules/auth"
	appjwt "go-fiber-starter/pkg/jwt"
	"go-fiber-starter/pkg/utils"
	"net/http"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Auth struct {
	auth      auth.Service
	jwtConfig appjwt.Config
	logger    *zap.Logger
}

func (a Auth) Register(ctx fiber.Ctx) error {
	registerReq, ok := middlewares.GetValidatedBody[auth.RegisterRequest](ctx)
	if !ok {
		a.logger.Error("register failed", zap.String("error", "validated body missing"))
		return helpers.ResError(ctx, http.StatusInternalServerError, "internal server error")
	}

	user, err := a.auth.Register(ctx.Context(), registerReq)

	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return helpers.ResError(ctx, http.StatusConflict, "username or email already registered")
		}

		a.logger.Error("register failed", zap.Error(err))

		return helpers.ResError(ctx, http.StatusInternalServerError, utils.GetErrorMessage(err))
	}

	return helpers.ResCreated(ctx, "user registered", user)
}

func (a Auth) Login(ctx fiber.Ctx) error {
	loginReq, ok := middlewares.GetValidatedBody[auth.LoginRequest](ctx)
	if !ok {
		a.logger.Error("login failed", zap.String("error", "validated body missing"))
		return helpers.ResError(ctx, http.StatusInternalServerError, "internal server error")
	}

	user, err := a.auth.Login(ctx.Context(), loginReq)

	if err != nil {
		if errors.Is(err, auth.ErrInvalidCredentials) {
			a.logger.Warn("login failed", zap.Error(err))
			return helpers.ResError(ctx, http.StatusUnauthorized, "invalid email or password")
		}

		a.logger.Error("login failed", zap.Error(err))

		return helpers.ResError(ctx, http.StatusInternalServerError, utils.GetErrorMessage(err))
	}

	token, err := a.jwtConfig.GenerateToken(int(user.ID), user.Role)

	if err != nil {
		a.logger.Error("token generation failed", zap.Error(err))
		return helpers.ResError(ctx, http.StatusInternalServerError, "token generation failed")
	}

	return helpers.ResOK(ctx, "login success", token)
}

func NewAuth(auth auth.Service, jwtConfig appjwt.Config, logger *zap.Logger) Auth {
	authHandler := Auth{
		auth:      auth,
		jwtConfig: jwtConfig,
		logger:    logger,
	}

	return authHandler
}
