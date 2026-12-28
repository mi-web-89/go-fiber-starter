package users

import "mime/multipart"

type EditProfileRequest struct {
	Username         string `form:"username" validate:"required"`
	Email            string `form:"email" validate:"required,email"`
	Address          string `form:"address" validate:"required"`
	ProfilePicture   string
	ProfilePictureID string
	File             *multipart.FileHeader
}
