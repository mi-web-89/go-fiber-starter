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

func (r register) Register(ctx context.Context, req *RegisterRequest) (models.User, error) {
	password, err := utils.GeneratePassword(req.Password)

	if err != nil {
		return models.User{}, err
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
		return models.User{}, err
	}

	return user, nil
}
