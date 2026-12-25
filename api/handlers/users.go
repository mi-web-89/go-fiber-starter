package handlers

import (
	"errors"
	"go-fiber-starter/api/middlewares"
	usersPkg "go-fiber-starter/modules/users"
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
	users    usersPkg.Service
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

	return ctx.Status(http.StatusOK).JSON(dtos.Response[usersPkg.User]{
		Status:  "success",
		Message: "user data",
		Data:    user,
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

	editReq := new(usersPkg.EditProfileRequest)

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

	file, err := ctx.FormFile("file")

	var previousPictureID, uploadedPictureID string

	if file != nil {
		if err != nil {
			return ctx.Status(http.StatusUnprocessableEntity).JSON(dtos.Response[any]{
				Status:  "failed",
				Message: "file not found",
			})
		}

		if file.Size > maxProfilePictureSize {
			return ctx.Status(http.StatusUnprocessableEntity).JSON(dtos.Response[any]{
				Status:  "failed",
				Message: "file too large (max 2MB)",
			})
		}

		ext := strings.ToLower(filepath.Ext(file.Filename))

		isFileValid := utils.ValidateFile(ext)

		if !isFileValid {
			return ctx.Status(http.StatusUnprocessableEntity).JSON(dtos.Response[any]{
				Status:  "failed",
				Message: "invalid file format",
			})
		}

		contentType, err := detectImageContentType(file)
		if err != nil || (contentType != "image/png" && contentType != "image/jpeg") {
			return ctx.Status(http.StatusUnprocessableEntity).JSON(dtos.Response[any]{
				Status:  "failed",
				Message: "invalid file format",
			})
		}

		resp, err := u.uploader.UploadFile(ctx.Context(), file, uploader.UploadParams{})

		if err != nil {
			return ctx.Status(http.StatusInternalServerError).JSON(dtos.Response[any]{
				Status:  "failed",
				Message: "upload failed",
			})
		}

		editReq.ProfilePicture = resp.SecureURL
		editReq.ProfilePictureID = resp.PublicID
		previousPictureID = userRecord.ProfilePictureID
		uploadedPictureID = resp.PublicID
	} else {
		editReq.ProfilePicture = userRecord.ProfilePicture
		editReq.ProfilePictureID = userRecord.ProfilePictureID
	}

	user, err := u.users.Update(ctx.Context(), editReq, uint(userID))

	if err != nil {
		if uploadedPictureID != "" {
			if _, delErr := u.uploader.DeleteFile(ctx.Context(), uploadedPictureID, constant.RESOURCE_IMAGE, uploader.UploadParams{}); delErr != nil {
				log.Printf("failed to delete newly uploaded profile picture %s: %v", uploadedPictureID, delErr)
			}
		}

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

	if previousPictureID != "" {
		if _, delErr := u.uploader.DeleteFile(ctx.Context(), previousPictureID, constant.RESOURCE_IMAGE, uploader.UploadParams{}); delErr != nil {
			log.Printf("failed to delete old profile picture %s: %v", previousPictureID, delErr)
		}
	}

	return ctx.Status(http.StatusOK).JSON(dtos.Response[usersPkg.User]{
		Status:  "success",
		Message: "profile updated",
		Data:    user,
	})
}

func NewUsers(users usersPkg.Service, uploader fileupload.Uploader) Users {
	usersHandler := Users{
		users:    users,
		uploader: uploader,
	}

	return usersHandler
}
