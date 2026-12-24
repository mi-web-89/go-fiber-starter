package auth

import (
	"context"
	"go-fiber-starter/db/models"
	"go-fiber-starter/pkg/utils"

	"gorm.io/gorm"
)

type register struct {
	repository *gorm.DB
}

func (r register) Register(ctx context.Context, req *RegisterRequest) (User, error) {
	password, err := utils.GeneratePassword(req.Password)

	if err != nil {
		return User{}, err
	}

	user := models.User{
		Username:   req.Username,
		Email:      req.Email,
		Address:    req.Address,
		ProvinceID: req.ProvinceID,
		CityID:     req.CityID,
		DistrictID: req.DistrictID,
		Password:   string(password),
		Role:       models.Enduser,
	}

	result := r.repository.WithContext(ctx).Create(&user)

	if err := result.Error; err != nil {
		return User{}, err
	}

	return User{
		ID:             user.ID,
		Username:       user.Username,
		Email:          user.Email,
		Password:       user.Password,
		Address:        user.Address,
		ProvinceID:     user.ProvinceID,
		CityID:         user.CityID,
		DistrictID:     user.DistrictID,
		ProfilePicture: user.ProfilePicture,
		Role:           string(user.Role),
		CreatedAt:      user.CreatedAt,
		UpdatedAt:      user.UpdatedAt,
		DeletedAt:      user.DeletedAt,
	}, nil
}
