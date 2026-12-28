package users

import (
	"context"
	"go-fiber-starter/db/models"

	"gorm.io/gorm"
)

type update struct {
	repository *gorm.DB
	get
}

func (u update) Update(ctx context.Context, editReq *EditProfileRequest, id uint) (models.User, error) {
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
