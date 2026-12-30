package handlers

import (
	"errors"
	"go-fiber-starter/api/helpers"
	"go-fiber-starter/api/middlewares"
	"go-fiber-starter/modules/users"
	"go-fiber-starter/pkg/fileupload"
	"net/http"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Users struct {
	users  users.Service
	logger *zap.Logger
}

func (u Users) GetProfile(ctx fiber.Ctx) error {
	userID, err := middlewares.GetUserID(ctx)

	if err != nil {
		return helpers.ResError(ctx, http.StatusUnauthorized, "invalid token")
	}

	user, err := u.users.GetProfile(ctx.Context(), uint(userID))

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return helpers.ResError(ctx, http.StatusNotFound, "user not found")
		}

		u.logger.Error("get profile failed", zap.Error(err))
		return helpers.ResError(ctx, http.StatusInternalServerError, "internal server error")
	}

	return helpers.ResOK(ctx, "user data", user)
}

func (u Users) EditProfile(ctx fiber.Ctx) error {
	userID, err := middlewares.GetUserID(ctx)

	if err != nil {
		return helpers.ResError(ctx, http.StatusUnauthorized, "invalid token")
	}

	editReq, ok := middlewares.GetValidatedBody[users.EditProfileRequest](ctx)
	if !ok {
		u.logger.Error("edit profile failed", zap.String("error", "validated body missing"))
		return helpers.ResError(ctx, http.StatusInternalServerError, "internal server error")
	}

	file, _ := ctx.FormFile("file")
	if file != nil {
		editReq.File = file
	}

	user, err := u.users.Update(ctx.Context(), editReq, uint(userID))

	if err != nil {
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			return helpers.ResError(ctx, http.StatusNotFound, "user not found")
		case errors.Is(err, fileupload.ErrFileTooLarge):
			return helpers.ResError(ctx, http.StatusUnprocessableEntity, "file too large (max 2MB)")
		case errors.Is(err, fileupload.ErrInvalidFileFormat):
			return helpers.ResError(ctx, http.StatusUnprocessableEntity, "invalid file format")
		case errors.Is(err, gorm.ErrDuplicatedKey):
			return helpers.ResError(ctx, http.StatusConflict, "username or email already registered")
		case errors.Is(err, fileupload.ErrUploadFailed):
			u.logger.Error("update profile failed", zap.Error(err))
			return helpers.ResError(ctx, http.StatusInternalServerError, "upload failed")
		default:
			u.logger.Error("update profile failed", zap.Error(err))
			return helpers.ResError(ctx, http.StatusInternalServerError, "internal server error")
		}
	}

	return helpers.ResOK(ctx, "profile updated", user)
}

func NewUsers(users users.Service, logger *zap.Logger) Users {
	usersHandler := Users{
		users:  users,
		logger: logger,
	}

	return usersHandler
}
