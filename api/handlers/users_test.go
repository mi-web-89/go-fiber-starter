package handlers_test

import (
	"encoding/json"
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

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func newEditProfileTestApp(svc users.Service, withValidation bool) *fiber.App {
	handler := handlers.NewUsers(svc, nil, zap.NewNop())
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
	existing := models.User{
		ID:               1,
		ProfilePicture:   "https://example.com/old.png",
		ProfilePictureID: "old-id",
	}
	updated := models.User{
		ID:       1,
		Username: "newuser",
		Email:    "new@example.com",
		Address:  "newaddr",
	}

	svc.EXPECT().
		GetProfile(mock.Anything, uint(1)).
		Return(existing, nil).
		Once()
	svc.EXPECT().
		Update(mock.Anything, mock.MatchedBy(func(req *users.EditProfileRequest) bool {
			return req.Username == "newuser" &&
				req.Email == "new@example.com" &&
				req.Address == "newaddr" &&
				req.ProfilePicture == existing.ProfilePicture &&
				req.ProfilePictureID == existing.ProfilePictureID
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
	svc.AssertNumberOfCalls(t, "GetProfile", 1)
	svc.AssertNumberOfCalls(t, "Update", 1)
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
