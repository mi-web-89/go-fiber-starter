package auth

import (
	"context"
	"go-fiber-starter/db/models"

	"gorm.io/gorm"
)

type Service interface {
	Register(ctx context.Context, req *RegisterRequest) (models.User, error)
	Login(ctx context.Context, req *LoginRequest) (models.User, error)
}

type service struct {
	register
	login
}

var _ Service = (*service)(nil)

func New(repository *gorm.DB) Service {
	return service{
		register: register{repository: repository},
		login:    login{repository: repository},
	}
}
