package auth

import (
	"context"
	"errors"
	"go-fiber-starter/pkg/utils"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var ErrInvalidCredentials = errors.New("invalid credentials")

type login struct {
	repository *gorm.DB
}

func (l login) Login(ctx context.Context, req *LoginRequest) (User, error) {
	user := new(User)

	if len(req.Password) > 72 {
		return User{}, ErrInvalidCredentials
	}

	err := l.repository.WithContext(ctx).First(user, "email = ?", req.Email).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return User{}, ErrInvalidCredentials
		}
		return User{}, err
	}

	err = utils.ComparePassword(user.Password, req.Password)

	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return User{}, ErrInvalidCredentials
		}
		return User{}, err
	}

	return *user, nil
}
