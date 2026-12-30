package users

import (
	"bytes"
	"context"
	"errors"
	"mime/multipart"
	"regexp"
	"testing"

	"go-fiber-starter/db/models"
	"go-fiber-starter/pkg/fileupload"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type fakeUploader struct {
	uploadResult *fileupload.FileUploadResult
	uploadErr    error
	deleteErr    error
	uploadCalls  int
	deleteCalls  []string
}

func (f *fakeUploader) UploadFile(ctx context.Context, file *multipart.FileHeader, options uploader.UploadParams) (*fileupload.FileUploadResult, error) {
	f.uploadCalls++

	if f.uploadErr != nil {
		return nil, f.uploadErr
	}

	return f.uploadResult, nil
}

func (f *fakeUploader) DeleteFile(ctx context.Context, fileID string, resourceType string, options uploader.UploadParams) (*uploader.DestroyResult, error) {
	f.deleteCalls = append(f.deleteCalls, fileID)

	if f.deleteErr != nil {
		return nil, f.deleteErr
	}

	return &uploader.DestroyResult{}, nil
}

func setupUsersMockDB(t *testing.T) (*gorm.DB, sqlmock.Sqlmock) {
	t.Helper()

	mockDB, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = mockDB.Close() })

	gormDB, err := gorm.Open(
		postgres.New(postgres.Config{Conn: mockDB}),
		&gorm.Config{SkipDefaultTransaction: true},
	)
	require.NoError(t, err)

	return gormDB, mock
}

func newTestService(gormDB *gorm.DB, uploader fileupload.Uploader) Service {
	imageUploader := fileupload.NewImageUploader(uploader, fileupload.ImageConfig{
		MaxSizeBytes: fileupload.DefaultMaxImageSize,
	})

	return New(gormDB, imageUploader, zap.NewNop())
}

func makeFileHeader(t *testing.T, filename string, content []byte) *multipart.FileHeader {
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

func userRows(user models.User) *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"id", "username", "email", "password", "address",
		"province_id", "city_id", "district_id",
		"profile_picture", "profile_picture_id", "role",
		"created_at", "updated_at", "deleted_at",
	}).AddRow(
		int64(user.ID), user.Username, user.Email, user.Password, user.Address,
		int64(user.ProvinceID), int64(user.CityID), int64(user.DistrictID),
		user.ProfilePicture, user.ProfilePictureID, string(user.Role),
		nil, nil, nil,
	)
}

func existingUser() models.User {
	return models.User{
		ID:               1,
		Username:         "olduser",
		Email:            "old@example.com",
		Address:          "oldaddr",
		ProfilePicture:   "https://example.com/old.png",
		ProfilePictureID: "old-id",
		Role:             models.Enduser,
	}
}

func editProfileReq() *EditProfileRequest {
	return &EditProfileRequest{
		Username: "newuser",
		Email:    "new@example.com",
		Address:  "newaddr",
	}
}

func expectSelectUser(mock sqlmock.Sqlmock, user models.User) {
	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users" WHERE id =`)).
		WithArgs(uint(1), 1).
		WillReturnRows(userRows(user))
}

func TestUpdate_WithoutFilePreservesProfilePicture(t *testing.T) {
	gormDB, mock := setupUsersMockDB(t)
	uploader := &fakeUploader{}
	svc := newTestService(gormDB, uploader)

	existing := existingUser()
	updated := existing
	updated.Username = "newuser"
	updated.Email = "new@example.com"
	updated.Address = "newaddr"

	expectSelectUser(mock, existing)
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "users" SET`)).
		WithArgs("newuser", "new@example.com", "newaddr", existing.ProfilePicture, existing.ProfilePictureID, sqlmock.AnyArg(), uint(1)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	expectSelectUser(mock, updated)

	user, err := svc.Update(context.Background(), editProfileReq(), 1)
	require.NoError(t, err)
	require.Equal(t, updated.Username, user.Username)
	require.Equal(t, existing.ProfilePicture, user.ProfilePicture)
	require.Equal(t, existing.ProfilePictureID, user.ProfilePictureID)
	require.Equal(t, 0, uploader.uploadCalls)
	require.Empty(t, uploader.deleteCalls)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUpdate_WithValidFileUploadsAndDeletesOldPicture(t *testing.T) {
	gormDB, mock := setupUsersMockDB(t)
	uploader := &fakeUploader{
		uploadResult: &fileupload.FileUploadResult{
			SecureURL: "https://example.com/new.png",
			PublicID:  "new-id",
		},
	}
	svc := newTestService(gormDB, uploader)

	existing := existingUser()
	updated := existing
	updated.Username = "newuser"
	updated.Email = "new@example.com"
	updated.Address = "newaddr"
	updated.ProfilePicture = uploader.uploadResult.SecureURL
	updated.ProfilePictureID = uploader.uploadResult.PublicID

	req := editProfileReq()
	req.File = makeFileHeader(t, "avatar.png", []byte("\x89PNG\r\n\x1a\n"))

	expectSelectUser(mock, existing)
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "users" SET`)).
		WithArgs("newuser", "new@example.com", "newaddr", "https://example.com/new.png", "new-id", sqlmock.AnyArg(), uint(1)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	expectSelectUser(mock, updated)

	user, err := svc.Update(context.Background(), req, 1)
	require.NoError(t, err)
	require.Equal(t, "https://example.com/new.png", user.ProfilePicture)
	require.Equal(t, "new-id", user.ProfilePictureID)
	require.Equal(t, 1, uploader.uploadCalls)
	require.Equal(t, []string{"old-id"}, uploader.deleteCalls)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUpdate_RejectsOversizedFile(t *testing.T) {
	gormDB, mock := setupUsersMockDB(t)
	uploader := &fakeUploader{}
	svc := newTestService(gormDB, uploader)

	req := editProfileReq()
	req.File = makeFileHeader(t, "avatar.png", []byte("\x89PNG\r\n\x1a\n"))
	req.File.Size = fileupload.DefaultMaxImageSize + 1

	expectSelectUser(mock, existingUser())

	_, err := svc.Update(context.Background(), req, 1)
	require.ErrorIs(t, err, fileupload.ErrFileTooLarge)
	require.Equal(t, 0, uploader.uploadCalls)
	require.Empty(t, uploader.deleteCalls)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUpdate_RejectsInvalidExtension(t *testing.T) {
	gormDB, mock := setupUsersMockDB(t)
	uploader := &fakeUploader{}
	svc := newTestService(gormDB, uploader)

	req := editProfileReq()
	req.File = makeFileHeader(t, "avatar.gif", []byte("\x89PNG\r\n\x1a\n"))

	expectSelectUser(mock, existingUser())

	_, err := svc.Update(context.Background(), req, 1)
	require.ErrorIs(t, err, fileupload.ErrInvalidFileFormat)
	require.Equal(t, 0, uploader.uploadCalls)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUpdate_RejectsInvalidContent(t *testing.T) {
	gormDB, mock := setupUsersMockDB(t)
	uploader := &fakeUploader{}
	svc := newTestService(gormDB, uploader)

	req := editProfileReq()
	req.File = makeFileHeader(t, "avatar.png", []byte("not an image"))

	expectSelectUser(mock, existingUser())

	_, err := svc.Update(context.Background(), req, 1)
	require.ErrorIs(t, err, fileupload.ErrInvalidFileFormat)
	require.Equal(t, 0, uploader.uploadCalls)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUpdate_UploadFailureReturnsErrUploadFailed(t *testing.T) {
	gormDB, mock := setupUsersMockDB(t)
	uploader := &fakeUploader{uploadErr: errors.New("cloudinary down")}
	svc := newTestService(gormDB, uploader)

	req := editProfileReq()
	req.File = makeFileHeader(t, "avatar.png", []byte("\x89PNG\r\n\x1a\n"))

	expectSelectUser(mock, existingUser())

	_, err := svc.Update(context.Background(), req, 1)
	require.ErrorIs(t, err, fileupload.ErrUploadFailed)
	require.ErrorContains(t, err, "cloudinary down")
	require.Equal(t, 1, uploader.uploadCalls)
	require.Empty(t, uploader.deleteCalls)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUpdate_DBUpdateFailureDeletesNewlyUploadedFile(t *testing.T) {
	gormDB, mock := setupUsersMockDB(t)
	uploader := &fakeUploader{
		uploadResult: &fileupload.FileUploadResult{
			SecureURL: "https://example.com/new.png",
			PublicID:  "new-id",
		},
	}
	svc := newTestService(gormDB, uploader)

	req := editProfileReq()
	req.File = makeFileHeader(t, "avatar.png", []byte("\x89PNG\r\n\x1a\n"))

	expectSelectUser(mock, existingUser())
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "users" SET`)).
		WithArgs("newuser", "new@example.com", "newaddr", "https://example.com/new.png", "new-id", sqlmock.AnyArg(), uint(1)).
		WillReturnError(errors.New("update failed"))

	_, err := svc.Update(context.Background(), req, 1)
	require.ErrorContains(t, err, "update failed")
	require.Equal(t, 1, uploader.uploadCalls)
	require.Equal(t, []string{"new-id"}, uploader.deleteCalls)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUpdate_DuplicateKeyDeletesNewlyUploadedFile(t *testing.T) {
	gormDB, mock := setupUsersMockDB(t)
	uploader := &fakeUploader{
		uploadResult: &fileupload.FileUploadResult{
			SecureURL: "https://example.com/new.png",
			PublicID:  "new-id",
		},
	}
	svc := newTestService(gormDB, uploader)

	req := editProfileReq()
	req.File = makeFileHeader(t, "avatar.png", []byte("\x89PNG\r\n\x1a\n"))

	expectSelectUser(mock, existingUser())
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "users" SET`)).
		WithArgs("newuser", "new@example.com", "newaddr", "https://example.com/new.png", "new-id", sqlmock.AnyArg(), uint(1)).
		WillReturnError(gorm.ErrDuplicatedKey)

	_, err := svc.Update(context.Background(), req, 1)
	require.ErrorIs(t, err, gorm.ErrDuplicatedKey)
	require.Equal(t, []string{"new-id"}, uploader.deleteCalls)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUpdate_DeleteOldPictureFailureStillSucceeds(t *testing.T) {
	gormDB, mock := setupUsersMockDB(t)
	uploader := &fakeUploader{
		uploadResult: &fileupload.FileUploadResult{
			SecureURL: "https://example.com/new.png",
			PublicID:  "new-id",
		},
		deleteErr: errors.New("delete failed"),
	}
	svc := newTestService(gormDB, uploader)

	existing := existingUser()
	updated := existing
	updated.Username = "newuser"
	updated.Email = "new@example.com"
	updated.Address = "newaddr"
	updated.ProfilePicture = uploader.uploadResult.SecureURL
	updated.ProfilePictureID = uploader.uploadResult.PublicID

	req := editProfileReq()
	req.File = makeFileHeader(t, "avatar.png", []byte("\x89PNG\r\n\x1a\n"))

	expectSelectUser(mock, existing)
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "users" SET`)).
		WithArgs("newuser", "new@example.com", "newaddr", "https://example.com/new.png", "new-id", sqlmock.AnyArg(), uint(1)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	expectSelectUser(mock, updated)

	user, err := svc.Update(context.Background(), req, 1)
	require.NoError(t, err)
	require.Equal(t, "new-id", user.ProfilePictureID)
	require.Equal(t, []string{"old-id"}, uploader.deleteCalls)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestUpdate_NoOldPictureSkipsDelete(t *testing.T) {
	gormDB, mock := setupUsersMockDB(t)
	uploader := &fakeUploader{
		uploadResult: &fileupload.FileUploadResult{
			SecureURL: "https://example.com/new.png",
			PublicID:  "new-id",
		},
	}
	svc := newTestService(gormDB, uploader)

	existing := existingUser()
	existing.ProfilePicture = ""
	existing.ProfilePictureID = ""

	updated := existing
	updated.Username = "newuser"
	updated.Email = "new@example.com"
	updated.Address = "newaddr"
	updated.ProfilePicture = uploader.uploadResult.SecureURL
	updated.ProfilePictureID = uploader.uploadResult.PublicID

	req := editProfileReq()
	req.File = makeFileHeader(t, "avatar.png", []byte("\x89PNG\r\n\x1a\n"))

	expectSelectUser(mock, existing)
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "users" SET`)).
		WithArgs("newuser", "new@example.com", "newaddr", "https://example.com/new.png", "new-id", sqlmock.AnyArg(), uint(1)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	expectSelectUser(mock, updated)

	_, err := svc.Update(context.Background(), req, 1)
	require.NoError(t, err)
	require.Equal(t, 1, uploader.uploadCalls)
	require.Empty(t, uploader.deleteCalls)
	require.NoError(t, mock.ExpectationsWereMet())
}
