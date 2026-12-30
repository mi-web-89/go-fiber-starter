package fileupload

import (
	"context"
	"errors"
	"fmt"
	"go-fiber-starter/pkg/constant"
	"go-fiber-starter/pkg/utils"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
)

const DefaultMaxImageSize int64 = 2 * 1024 * 1024

var (
	ErrFileTooLarge      = errors.New("file too large")
	ErrInvalidFileFormat = errors.New("invalid file format")
	ErrUploadFailed      = errors.New("upload failed")
)

type ImageConfig struct {
	MaxSizeBytes int64
}

type ImageUploader interface {
	Upload(ctx context.Context, file *multipart.FileHeader) (*FileUploadResult, error)
	Delete(ctx context.Context, publicID string) error
}

type imageUploader struct {
	uploader Uploader
	maxSize  int64
}

func NewImageUploader(uploader Uploader, cfg ImageConfig) ImageUploader {
	maxSize := cfg.MaxSizeBytes
	if maxSize <= 0 {
		maxSize = DefaultMaxImageSize
	}

	return &imageUploader{
		uploader: uploader,
		maxSize:  maxSize,
	}
}

func detectImageContentType(file *multipart.FileHeader) (string, error) {
	f, err := file.Open()
	if err != nil {
		return "", err
	}
	defer f.Close()

	buffer := make([]byte, 512)
	n, err := f.Read(buffer)
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}

	return http.DetectContentType(buffer[:n]), nil
}

func (u *imageUploader) Upload(ctx context.Context, file *multipart.FileHeader) (*FileUploadResult, error) {
	if file == nil {
		return nil, fmt.Errorf("%w: file is nil", ErrInvalidFileFormat)
	}

	if file.Size > u.maxSize {
		return nil, ErrFileTooLarge
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !utils.ValidateFile(ext) {
		return nil, ErrInvalidFileFormat
	}

	contentType, err := detectImageContentType(file)
	if err != nil || (contentType != "image/png" && contentType != "image/jpeg") {
		return nil, ErrInvalidFileFormat
	}

	resp, err := u.uploader.UploadFile(ctx, file, uploader.UploadParams{})
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUploadFailed, err)
	}

	if resp == nil {
		return nil, fmt.Errorf("%w: empty upload response", ErrUploadFailed)
	}

	return resp, nil
}

func (u *imageUploader) Delete(ctx context.Context, publicID string) error {
	if publicID == "" {
		return nil
	}

	if _, err := u.uploader.DeleteFile(ctx, publicID, constant.RESOURCE_IMAGE, uploader.UploadParams{}); err != nil {
		return fmt.Errorf("delete image: %w", err)
	}

	return nil
}
