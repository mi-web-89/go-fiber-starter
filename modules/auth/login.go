package auth

import (
	"context"
	"errors"
	"go-fiber-starter/db/models"
	"go-fiber-starter/pkg/utils"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var ErrInvalidCredentials = errors.New("invalid credentials")

type login struct {
	repository *gorm.DB
}

func (l login) Login(ctx context.Context, req *LoginRequest) (models.User, error) {
	user := new(models.User)

	if len(req.Password) > 72 {
		return models.User{}, ErrInvalidCredentials
	}

	err := l.repository.WithContext(ctx).First(user, "email = ?", req.Email).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return models.User{}, ErrInvalidCredentials
		}
		return models.User{}, err
	}

	err = utils.ComparePassword(user.Password, req.Password)

	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return models.User{}, ErrInvalidCredentials
		}
		return models.User{}, err
	}

	return *user, nil
}
