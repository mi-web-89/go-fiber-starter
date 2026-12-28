package handlers

import (
	"errors"
	"go-fiber-starter/api/middlewares"
	"go-fiber-starter/db/models"
	"go-fiber-starter/modules/users"
	"go-fiber-starter/pkg/constant"
	"go-fiber-starter/pkg/dtos"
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
	"gorm.io/gorm"
)

const maxProfilePictureSize int64 = 2 * 1024 * 1024

type Users struct {
	users    users.Service
	uploader fileupload.Uploader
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
		return ctx.Status(http.StatusUnauthorized).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: "invalid token",
		})
	}

	user, err := u.users.GetProfile(ctx.Context(), uint(userID))

	if err != nil {
		return ctx.Status(http.StatusNotFound).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: utils.GetErrorMessage(err),
		})
	}

	return ctx.Status(http.StatusOK).JSON(dtos.Response[models.User]{
		Status:  "success",
		Message: "user data",
		Data:    user,
	})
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

func editProfileUpdateError(ctx fiber.Ctx, err error) error {
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return ctx.Status(http.StatusConflict).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: "username or email already registered",
		})
	}

	return ctx.Status(http.StatusInternalServerError).JSON(dtos.Response[any]{
		Status:  "failed",
		Message: utils.GetErrorMessage(err),
	})
}

func (u Users) EditProfile(ctx fiber.Ctx) error {
	userID, err := middlewares.GetUserID(ctx)

	if err != nil {
		return ctx.Status(http.StatusUnauthorized).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: "invalid token",
		})
	}

	editReq := new(users.EditProfileRequest)

	if err := ctx.Bind().All(editReq); err != nil {
		return ctx.Status(http.StatusBadRequest).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: "invalid request",
		})
	}

	if err := utils.ValidateStruct(editReq); err != nil {
		return ctx.Status(http.StatusUnprocessableEntity).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: "validation failed",
			Data:    utils.GetValidationErrMessages(err.Error()),
		})
	}

	userRecord, err := u.users.GetProfile(ctx.Context(), uint(userID))

	if err != nil {
		return ctx.Status(http.StatusNotFound).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: "user not found",
		})
	}

	previousPictureID, uploadedPictureID, pictureErr := u.prepareProfilePicture(ctx, editReq, userRecord)
	if pictureErr != nil {
		return ctx.Status(pictureErr.status).JSON(dtos.Response[any]{
			Status:  "failed",
			Message: pictureErr.message,
		})
	}

	user, err := u.users.Update(ctx.Context(), editReq, uint(userID))

	if err != nil {
		u.deleteProfilePicture(ctx, uploadedPictureID, "newly uploaded")
		return editProfileUpdateError(ctx, err)
	}

	u.deleteProfilePicture(ctx, previousPictureID, "old")

	return ctx.Status(http.StatusOK).JSON(dtos.Response[models.User]{
		Status:  "success",
		Message: "profile updated",
		Data:    user,
	})
}

func NewUsers(users users.Service, uploader fileupload.Uploader) Users {
	usersHandler := Users{
		users:    users,
		uploader: uploader,
	}

	return usersHandler
}
