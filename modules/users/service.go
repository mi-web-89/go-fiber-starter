package users

import (
	"context"
	"go-fiber-starter/db/models"
	"go-fiber-starter/pkg/fileupload"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Service interface {
	GetProfile(ctx context.Context, userID uint) (models.User, error)
	Update(ctx context.Context, editReq *EditProfileRequest, id uint) (models.User, error)
}

type service struct {
	get
	update
}

var _ Service = (*service)(nil)

func New(repository *gorm.DB, imageUploader fileupload.ImageUploader, logger *zap.Logger) Service {
	getService := get{repository: repository}

	return service{
		get: getService,
		update: update{
			repository:    repository,
			get:           getService,
			imageUploader: imageUploader,
			logger:        logger,
		},
	}
}
