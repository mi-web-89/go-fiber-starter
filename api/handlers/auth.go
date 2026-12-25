package handlers

import (
	"errors"
	"go-fiber-starter/api/middlewares"
	"go-fiber-starter/db/models"
	"go-fiber-starter/modules/auth"
	"go-fiber-starter/pkg/dtos"
	"go-fiber-starter/pkg/utils"
	"net/http"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Auth struct {
	auth      auth.Service
	jwtConfig middlewares.JWTConfig
	logger    *zap.Logger
}

func (a Auth) Register(ctx fiber.Ctx) error {
	registerReq := new(auth.RegisterRequest)

	if err := ctx.Bind().JSON(registerReq); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: "invalid request",
		})
	}

	if err := utils.ValidateStruct(registerReq); err != nil {
		return ctx.Status(http.StatusUnprocessableEntity).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: "validation failed",
			Data:    utils.GetValidationErrMessages(err.Error()),
		})
	}

	user, err := a.auth.Register(ctx.Context(), registerReq)

	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return ctx.Status(http.StatusConflict).JSON(dtos.Response[any]{
				Status:  "failed",
				Message: "username or email already registered",
			})
		}

		a.logger.Error("register failed", zap.Error(err))

		return ctx.Status(http.StatusInternalServerError).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: utils.GetErrorMessage(err),
		})
	}

	return ctx.Status(http.StatusCreated).JSON(dtos.Response[auth.User]{
		Status:  "success",
		Message: "user registered",
		Data:    user,
	})
}

func (a Auth) Login(ctx fiber.Ctx) error {
	loginReq := new(auth.LoginRequest)

	if err := ctx.Bind().JSON(loginReq); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: "invalid request",
		})
	}

	if err := utils.ValidateStruct(loginReq); err != nil {
		return ctx.Status(http.StatusUnprocessableEntity).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: "validation failed",
			Data:    utils.GetValidationErrMessages(err.Error()),
		})
	}

	user, err := a.auth.Login(ctx.Context(), loginReq)

	if err != nil {
		if errors.Is(err, auth.ErrInvalidCredentials) {
			a.logger.Warn("login failed", zap.Error(err))
			return ctx.Status(http.StatusUnauthorized).JSON(dtos.Response[any]{
				Status:  "failed",
				Message: "invalid email or password",
			})
		}

		a.logger.Error("login failed", zap.Error(err))

		return ctx.Status(http.StatusInternalServerError).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: utils.GetErrorMessage(err),
		})
	}

	token, err := a.jwtConfig.GenerateToken(int(user.ID), models.Role(user.Role))

	if err != nil {
		return ctx.Status(http.StatusInternalServerError).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: "token generation failed",
		})
	}

	return ctx.Status(http.StatusOK).JSON(dtos.Response[string]{
		Status:  "success",
		Message: "login success",
		Data:    token,
	})
}

func NewAuth(auth auth.Service, jwtConfig middlewares.JWTConfig, logger *zap.Logger) Auth {
	authHandler := Auth{
		auth:      auth,
		jwtConfig: jwtConfig,
		logger:    logger,
	}

	return authHandler
}
