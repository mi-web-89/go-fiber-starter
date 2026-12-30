package users

import (
	"context"
	"go-fiber-starter/db/models"
	"go-fiber-starter/pkg/fileupload"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

type update struct {
	repository *gorm.DB
	get
	imageUploader fileupload.ImageUploader
	logger        *zap.Logger
}

func (u update) Update(ctx context.Context, editReq *EditProfileRequest, id uint) (models.User, error) {
	currentUser, err := u.get.GetProfile(ctx, id)
	if err != nil {
		return models.User{}, err
	}

	editReq.ProfilePicture = currentUser.ProfilePicture
	editReq.ProfilePictureID = currentUser.ProfilePictureID

	uploadedNewPicture := false
	if editReq.File != nil {
		resp, err := u.imageUploader.Upload(ctx, editReq.File)
		if err != nil {
			return models.User{}, err
		}

		editReq.ProfilePicture = resp.SecureURL
		editReq.ProfilePictureID = resp.PublicID
		uploadedNewPicture = true
	}

	record, err := u.updateRecord(ctx, editReq, id)
	if err != nil {
		if uploadedNewPicture {
			u.deleteProfilePicture(ctx, editReq.ProfilePictureID, "newly uploaded")
		}
		return models.User{}, err
	}

	if uploadedNewPicture {
		u.deleteProfilePicture(ctx, currentUser.ProfilePictureID, "old")
	}

	return record, nil
}

func (u update) updateRecord(ctx context.Context, editReq *EditProfileRequest, id uint) (models.User, error) {
	user := models.User{
		Username:         editReq.Username,
		Email:            editReq.Email,
		Address:          editReq.Address,
		ProfilePicture:   editReq.ProfilePicture,
		ProfilePictureID: editReq.ProfilePictureID,
	}

	result := u.repository.WithContext(ctx).Where("id = ?", id).Updates(&user)

	if err := result.Error; err != nil {
		return models.User{}, err
	}

	record, err := u.get.GetProfile(ctx, id)

	if err != nil {
		return models.User{}, err
	}

	return record, nil
}

func (u update) deleteProfilePicture(ctx context.Context, pictureID, pictureDescription string) {
	if pictureID == "" {
		return
	}

	if err := u.imageUploader.Delete(ctx, pictureID); err != nil {
		if u.logger != nil {
			u.logger.Error("failed to delete profile picture",
				zap.String("description", pictureDescription),
				zap.String("picture_id", pictureID),
				zap.Error(err),
			)
		}
	}
}
