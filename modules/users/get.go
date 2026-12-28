package users

import (
	"context"
	"go-fiber-starter/db/models"

	"gorm.io/gorm"
)

type get struct {
	repository *gorm.DB
}

func (g get) GetProfile(ctx context.Context, userID uint) (models.User, error) {
	user := new(models.User)

	err := g.repository.WithContext(ctx).First(user, "id = ?", userID).Error

	if err != nil {
		return models.User{}, err
	}

	return *user, nil
}
