package handlers_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"go-fiber-starter/api/handlers"
	"go-fiber-starter/api/middlewares"
	"go-fiber-starter/db/models"
	"go-fiber-starter/modules/users"
	usermocks "go-fiber-starter/modules/users/mocks"
	"go-fiber-starter/pkg/dtos"
	"go-fiber-starter/pkg/fileupload"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func newEditProfileTestApp(svc users.Service, withValidation bool) *fiber.App {
	handler := handlers.NewUsers(svc, zap.NewNop())
	cfg := testJWTConfig()
	app := fiber.New()
	if withValidation {
		app.Patch("/profile/edit",
			middlewares.JWTAuth(cfg),
			middlewares.VerifyToken(),
			middlewares.ValidateBody[users.EditProfileRequest](),
			handler.EditProfile,
		)
	} else {
		app.Patch("/profile/edit",
			middlewares.JWTAuth(cfg),
			middlewares.VerifyToken(),
			handler.EditProfile,
		)
	}
	return app
}

func editProfileToken(t *testing.T) string {
	t.Helper()
	token, err := testJWTConfig().GenerateToken(1, models.Enduser)
	require.NoError(t, err)
	return token
}

func TestEditProfileInvalidBodyReturns422AndSkipsService(t *testing.T) {
	svc := usermocks.NewMockService(t)
	app := newEditProfileTestApp(svc, true)

	req := httptest.NewRequest(
		http.MethodPatch,
		"/profile/edit",
		strings.NewReader("username=&email=not-an-email&address="),
	)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", "Bearer "+editProfileToken(t))

	resp, err := app.Test(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, fiber.StatusUnprocessableEntity, resp.StatusCode)
	svc.AssertNumberOfCalls(t, "GetProfile", 0)
	svc.AssertNumberOfCalls(t, "Update", 0)
}

func TestEditProfileValidBodyCallsServiceOnce(t *testing.T) {
	svc := usermocks.NewMockService(t)
	updated := models.User{
		ID:       1,
		Username: "newuser",
		Email:    "new@example.com",
		Address:  "newaddr",
	}

	svc.EXPECT().
		Update(mock.Anything, mock.MatchedBy(func(req *users.EditProfileRequest) bool {
			return req.Username == "newuser" &&
				req.Email == "new@example.com" &&
				req.Address == "newaddr" &&
				req.File == nil
		}), uint(1)).
		Return(updated, nil).
		Once()

	app := newEditProfileTestApp(svc, true)
	form := url.Values{
		"username": {"newuser"},
		"email":    {"new@example.com"},
		"address":  {"newaddr"},
	}
	req := httptest.NewRequest(http.MethodPatch, "/profile/edit", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", "Bearer "+editProfileToken(t))

	resp, err := app.Test(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	var result dtos.Response[models.User]
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&result))
	require.Equal(t, fiber.StatusOK, resp.StatusCode)
	require.Equal(t, uint(1), result.Data.ID)
	require.Equal(t, "newuser", result.Data.Username)
	svc.AssertNumberOfCalls(t, "GetProfile", 0)
	svc.AssertNumberOfCalls(t, "Update", 1)
}

func TestEditProfilePassesFileToService(t *testing.T) {
	svc := usermocks.NewMockService(t)
	updated := models.User{ID: 1, Username: "newuser"}

	svc.EXPECT().
		Update(mock.Anything, mock.MatchedBy(func(req *users.EditProfileRequest) bool {
			return req.Username == "newuser" &&
				req.Email == "new@example.com" &&
				req.Address == "newaddr" &&
				req.File != nil &&
				req.File.Filename == "avatar.png"
		}), uint(1)).
		Return(updated, nil).
		Once()

	app := newEditProfileTestApp(svc, true)

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	require.NoError(t, writer.WriteField("username", "newuser"))
	require.NoError(t, writer.WriteField("email", "new@example.com"))
	require.NoError(t, writer.WriteField("address", "newaddr"))
	part, err := writer.CreateFormFile("file", "avatar.png")
	require.NoError(t, err)
	_, err = part.Write([]byte("\x89PNG\r\n\x1a\n"))
	require.NoError(t, err)
	require.NoError(t, writer.Close())

	req := httptest.NewRequest(http.MethodPatch, "/profile/edit", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+editProfileToken(t))

	resp, err := app.Test(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	require.Equal(t, fiber.StatusOK, resp.StatusCode)
	svc.AssertNumberOfCalls(t, "Update", 1)
}

func TestEditProfileMapsServiceErrors(t *testing.T) {
	tests := []struct {
		name        string
		err         error
		wantStatus  int
		wantMessage string
	}{
		{
			name:        "user not found",
			err:         gorm.ErrRecordNotFound,
			wantStatus:  fiber.StatusNotFound,
			wantMessage: "user not found",
		},
		{
			name:        "file too large",
			err:         fileupload.ErrFileTooLarge,
			wantStatus:  fiber.StatusUnprocessableEntity,
			wantMessage: "file too large (max 2MB)",
		},
		{
			name:        "invalid file format",
			err:         fileupload.ErrInvalidFileFormat,
			wantStatus:  fiber.StatusUnprocessableEntity,
			wantMessage: "invalid file format",
		},
		{
			name:        "duplicate username or email",
			err:         gorm.ErrDuplicatedKey,
			wantStatus:  fiber.StatusConflict,
			wantMessage: "username or email already registered",
		},
		{
			name:        "upload failed",
			err:         fmt.Errorf("%w: cloudinary unavailable", fileupload.ErrUploadFailed),
			wantStatus:  fiber.StatusInternalServerError,
			wantMessage: "upload failed",
		},
		{
			name:        "unexpected error",
			err:         errors.New("database unavailable"),
			wantStatus:  fiber.StatusInternalServerError,
			wantMessage: "internal server error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := usermocks.NewMockService(t)
			svc.EXPECT().
				Update(mock.Anything, mock.Anything, uint(1)).
				Return(models.User{}, tt.err).
				Once()

			app := newEditProfileTestApp(svc, true)
			form := url.Values{
				"username": {"newuser"},
				"email":    {"new@example.com"},
				"address":  {"newaddr"},
			}
			req := httptest.NewRequest(http.MethodPatch, "/profile/edit", strings.NewReader(form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req.Header.Set("Authorization", "Bearer "+editProfileToken(t))

			resp, err := app.Test(req)
			require.NoError(t, err)
			defer resp.Body.Close()

			var result dtos.Response[any]
			require.NoError(t, json.NewDecoder(resp.Body).Decode(&result))
			require.Equal(t, tt.wantStatus, resp.StatusCode)
			require.Equal(t, tt.wantMessage, result.Message)
		})
	}
}

func TestEditProfileWithoutValidationMiddlewareReturns500(t *testing.T) {
	svc := usermocks.NewMockService(t)
	app := newEditProfileTestApp(svc, false)

	form := url.Values{
		"username": {"newuser"},
		"email":    {"new@example.com"},
		"address":  {"newaddr"},
	}
	req := httptest.NewRequest(http.MethodPatch, "/profile/edit", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", "Bearer "+editProfileToken(t))

	resp, err := app.Test(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	var result dtos.Response[any]
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&result))
	require.Equal(t, fiber.StatusInternalServerError, resp.StatusCode)
	require.Equal(t, "internal server error", result.Message)
	svc.AssertNumberOfCalls(t, "GetProfile", 0)
	svc.AssertNumberOfCalls(t, "Update", 0)
}
