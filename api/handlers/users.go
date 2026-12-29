package handlers

import (
	"errors"
	"go-fiber-starter/api/helpers"
	"go-fiber-starter/api/middlewares"
	"go-fiber-starter/db/models"
	"go-fiber-starter/modules/users"
	"go-fiber-starter/pkg/constant"
	"go-fiber-starter/pkg/fileupload"
	"go-fiber-starter/pkg/utils"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

const maxProfilePictureSize int64 = 2 * 1024 * 1024

type Users struct {
	users    users.Service
	uploader fileupload.Uploader
	logger   *zap.Logger
}

func detectImageContentType(file *multipart.FileHeader) (string, error) {
	f, err := file.Open()
	if err != nil {
		return "", err
	}
	defer f.Close()

	buffer := make([]byte, 512)
	n, err := f.Read(buffer)
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}

	return http.DetectContentType(buffer[:n]), nil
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

type profilePictureError struct {
	status  int
	message string
}

func (u Users) prepareProfilePicture(
	ctx fiber.Ctx,
	editReq *users.EditProfileRequest,
	userRecord models.User,
) (previousPictureID, uploadedPictureID string, responseErr *profilePictureError) {
	file, err := ctx.FormFile("file")
	if file == nil {
		editReq.ProfilePicture = userRecord.ProfilePicture
		editReq.ProfilePictureID = userRecord.ProfilePictureID
		return "", "", nil
	}

	if err != nil {
		return "", "", &profilePictureError{
			status:  http.StatusUnprocessableEntity,
			message: "file not found",
		}
	}

	if file.Size > maxProfilePictureSize {
		return "", "", &profilePictureError{
			status:  http.StatusUnprocessableEntity,
			message: "file too large (max 2MB)",
		}
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !utils.ValidateFile(ext) {
		return "", "", &profilePictureError{
			status:  http.StatusUnprocessableEntity,
			message: "invalid file format",
		}
	}

	contentType, err := detectImageContentType(file)
	if err != nil || (contentType != "image/png" && contentType != "image/jpeg") {
		return "", "", &profilePictureError{
			status:  http.StatusUnprocessableEntity,
			message: "invalid file format",
		}
	}

	resp, err := u.uploader.UploadFile(ctx.Context(), file, uploader.UploadParams{})
	if err != nil {
		u.logger.Error("upload profile picture failed", zap.Error(err))
		return "", "", &profilePictureError{
			status:  http.StatusInternalServerError,
			message: "upload failed",
		}
	}

	editReq.ProfilePicture = resp.SecureURL
	editReq.ProfilePictureID = resp.PublicID
	return userRecord.ProfilePictureID, resp.PublicID, nil
}

func (u Users) deleteProfilePicture(ctx fiber.Ctx, pictureID, pictureDescription string) {
	if pictureID == "" {
		return
	}

	if _, err := u.uploader.DeleteFile(ctx.Context(), pictureID, constant.RESOURCE_IMAGE, uploader.UploadParams{}); err != nil {
		log.Printf("failed to delete %s profile picture %s: %v", pictureDescription, pictureID, err)
	}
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

	userRecord, err := u.users.GetProfile(ctx.Context(), uint(userID))

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return helpers.ResError(ctx, http.StatusNotFound, "user not found")
		}

		u.logger.Error("get profile failed", zap.Error(err))
		return helpers.ResError(ctx, http.StatusInternalServerError, "internal server error")
	}

	previousPictureID, uploadedPictureID, pictureErr := u.prepareProfilePicture(ctx, editReq, userRecord)
	if pictureErr != nil {
		return helpers.ResError(ctx, pictureErr.status, pictureErr.message)
	}

	user, err := u.users.Update(ctx.Context(), editReq, uint(userID))

	if err != nil {
		u.deleteProfilePicture(ctx, uploadedPictureID, "newly uploaded")
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return helpers.ResError(ctx, http.StatusConflict, "username or email already registered")
		}

		u.logger.Error("update profile failed", zap.Error(err))
		return helpers.ResError(ctx, http.StatusInternalServerError, utils.GetErrorMessage(err))
	}

	u.deleteProfilePicture(ctx, previousPictureID, "old")

	return helpers.ResOK(ctx, "profile updated", user)
}

func NewUsers(users users.Service, uploader fileupload.Uploader, logger *zap.Logger) Users {
	usersHandler := Users{
		users:    users,
		uploader: uploader,
		logger:   logger,
	}

	return usersHandler
}
