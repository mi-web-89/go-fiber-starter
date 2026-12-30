package fileupload

import (
	"bytes"
	"context"
	"errors"
	"mime/multipart"
	"testing"

	"go-fiber-starter/pkg/constant"

	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
	"github.com/stretchr/testify/require"
)

type fakeStorageUploader struct {
	uploadResult *FileUploadResult
	uploadErr    error
	deleteErr    error
	uploadCalls  int
	deleteCalls  []deleteCall
}

type deleteCall struct {
	publicID     string
	resourceType string
}

func (f *fakeStorageUploader) UploadFile(ctx context.Context, file *multipart.FileHeader, options uploader.UploadParams) (*FileUploadResult, error) {
	f.uploadCalls++

	if f.uploadErr != nil {
		return nil, f.uploadErr
	}

	return f.uploadResult, nil
}

func (f *fakeStorageUploader) DeleteFile(ctx context.Context, fileID string, resourceType string, options uploader.UploadParams) (*uploader.DestroyResult, error) {
	f.deleteCalls = append(f.deleteCalls, deleteCall{
		publicID:     fileID,
		resourceType: resourceType,
	})

	if f.deleteErr != nil {
		return nil, f.deleteErr
	}

	return &uploader.DestroyResult{}, nil
}

func makeImageFile(t *testing.T, filename string, content []byte) *multipart.FileHeader {
	t.Helper()

	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	part, err := writer.CreateFormFile("file", filename)
	require.NoError(t, err)

	_, err = part.Write(content)
	require.NoError(t, err)
	require.NoError(t, writer.Close())

	reader := multipart.NewReader(&buf, writer.Boundary())
	form, err := reader.ReadForm(int64(len(content)) + 1024)
	require.NoError(t, err)
	t.Cleanup(func() { _ = form.RemoveAll() })

	files := form.File["file"]
	require.Len(t, files, 1)

	return files[0]
}

func TestImageUploader_Upload_Success(t *testing.T) {
	storage := &fakeStorageUploader{
		uploadResult: &FileUploadResult{
			SecureURL: "https://example.com/image.png",
			PublicID:  "image-id",
		},
	}
	imageUploader := NewImageUploader(storage, ImageConfig{})

	file := makeImageFile(t, "avatar.png", []byte("\x89PNG\r\n\x1a\n"))

	result, err := imageUploader.Upload(context.Background(), file)
	require.NoError(t, err)
	require.Equal(t, "https://example.com/image.png", result.SecureURL)
	require.Equal(t, "image-id", result.PublicID)
	require.Equal(t, 1, storage.uploadCalls)
}

func TestImageUploader_Upload_JPEGSuccess(t *testing.T) {
	storage := &fakeStorageUploader{
		uploadResult: &FileUploadResult{
			SecureURL: "https://example.com/image.jpg",
			PublicID:  "image-id",
		},
	}
	imageUploader := NewImageUploader(storage, ImageConfig{})

	file := makeImageFile(t, "avatar.jpg", []byte("\xff\xd8\xff\xe0"))

	result, err := imageUploader.Upload(context.Background(), file)
	require.NoError(t, err)
	require.Equal(t, "https://example.com/image.jpg", result.SecureURL)
	require.Equal(t, 1, storage.uploadCalls)
}

func TestImageUploader_Upload_RejectsOversizedFile(t *testing.T) {
	storage := &fakeStorageUploader{}
	imageUploader := NewImageUploader(storage, ImageConfig{})

	file := makeImageFile(t, "avatar.png", []byte("\x89PNG\r\n\x1a\n"))
	file.Size = DefaultMaxImageSize + 1

	_, err := imageUploader.Upload(context.Background(), file)
	require.ErrorIs(t, err, ErrFileTooLarge)
	require.Equal(t, 0, storage.uploadCalls)
}

func TestImageUploader_Upload_UsesCustomMaxSize(t *testing.T) {
	storage := &fakeStorageUploader{}
	imageUploader := NewImageUploader(storage, ImageConfig{MaxSizeBytes: 4})

	file := makeImageFile(t, "avatar.png", []byte("\x89PNG\r\n\x1a\n"))

	_, err := imageUploader.Upload(context.Background(), file)
	require.ErrorIs(t, err, ErrFileTooLarge)
	require.Equal(t, 0, storage.uploadCalls)
}

func TestImageUploader_Upload_RejectsNilFile(t *testing.T) {
	storage := &fakeStorageUploader{}
	imageUploader := NewImageUploader(storage, ImageConfig{})

	_, err := imageUploader.Upload(context.Background(), nil)
	require.ErrorIs(t, err, ErrInvalidFileFormat)
	require.Equal(t, 0, storage.uploadCalls)
}

func TestImageUploader_Upload_RejectsInvalidExtension(t *testing.T) {
	storage := &fakeStorageUploader{}
	imageUploader := NewImageUploader(storage, ImageConfig{})

	file := makeImageFile(t, "avatar.gif", []byte("\x89PNG\r\n\x1a\n"))

	_, err := imageUploader.Upload(context.Background(), file)
	require.ErrorIs(t, err, ErrInvalidFileFormat)
	require.Equal(t, 0, storage.uploadCalls)
}

func TestImageUploader_Upload_RejectsInvalidContent(t *testing.T) {
	storage := &fakeStorageUploader{}
	imageUploader := NewImageUploader(storage, ImageConfig{})

	file := makeImageFile(t, "avatar.png", []byte("not an image"))

	_, err := imageUploader.Upload(context.Background(), file)
	require.ErrorIs(t, err, ErrInvalidFileFormat)
	require.Equal(t, 0, storage.uploadCalls)
}

func TestImageUploader_Upload_ReturnsErrUploadFailed(t *testing.T) {
	storage := &fakeStorageUploader{uploadErr: errors.New("cloudinary down")}
	imageUploader := NewImageUploader(storage, ImageConfig{})

	file := makeImageFile(t, "avatar.png", []byte("\x89PNG\r\n\x1a\n"))

	_, err := imageUploader.Upload(context.Background(), file)
	require.ErrorIs(t, err, ErrUploadFailed)
	require.ErrorContains(t, err, "cloudinary down")
	require.Equal(t, 1, storage.uploadCalls)
}

func TestImageUploader_Upload_EmptyResponseReturnsErrUploadFailed(t *testing.T) {
	storage := &fakeStorageUploader{}
	imageUploader := NewImageUploader(storage, ImageConfig{})

	file := makeImageFile(t, "avatar.png", []byte("\x89PNG\r\n\x1a\n"))

	_, err := imageUploader.Upload(context.Background(), file)
	require.ErrorIs(t, err, ErrUploadFailed)
	require.Equal(t, 1, storage.uploadCalls)
}

func TestImageUploader_Delete_Success(t *testing.T) {
	storage := &fakeStorageUploader{}
	imageUploader := NewImageUploader(storage, ImageConfig{})

	err := imageUploader.Delete(context.Background(), "image-id")
	require.NoError(t, err)
	require.Equal(t, []deleteCall{
		{publicID: "image-id", resourceType: constant.RESOURCE_IMAGE},
	}, storage.deleteCalls)
}

func TestImageUploader_Delete_EmptyPublicIDSkipsStorage(t *testing.T) {
	storage := &fakeStorageUploader{}
	imageUploader := NewImageUploader(storage, ImageConfig{})

	err := imageUploader.Delete(context.Background(), "")
	require.NoError(t, err)
	require.Empty(t, storage.deleteCalls)
}

func TestImageUploader_Delete_ReturnsWrappedError(t *testing.T) {
	storage := &fakeStorageUploader{deleteErr: errors.New("storage down")}
	imageUploader := NewImageUploader(storage, ImageConfig{})

	err := imageUploader.Delete(context.Background(), "image-id")
	require.ErrorContains(t, err, "storage down")
	require.Equal(t, []deleteCall{
		{publicID: "image-id", resourceType: constant.RESOURCE_IMAGE},
	}, storage.deleteCalls)
}
