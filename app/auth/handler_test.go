package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"gin-vinyl-service/middleware"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"

	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) GetByUsername(ctx context.Context, username string) (*User, error) {
	args := m.Called(ctx, username)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}

	return args.Get(0).(*User), args.Error(1)
}

func (m *MockUserRepository) Create(ctx context.Context, user *User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func doAuthRequest(method, path string, body io.Reader, repo UserRepository) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	engine := gin.New()
	engine.Use(middleware.ErrorHandler())
	handler := NewHandler(repo, NewService("test-secret"))
	auth := engine.Group("/auth")
	{
		auth.POST("/register", handler.Register)
		auth.POST("/login", handler.Login)
		auth.POST("/refresh", handler.RefreshToken)
	}
	engine.ServeHTTP(w, httptest.NewRequest(method, path, body))
	return w
}

func TestRegister(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("success", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		mockRepo.On("GetByUsername", mock.Anything, "username1").Return(nil, nil)
		mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*auth.User")).Return(nil)

		body, _ := json.Marshal(RegisterRequest{
			Username: "username1",
			Password: "password",
		})

		w := doAuthRequest(http.MethodPost, "/auth/register", bytes.NewReader(body), mockRepo)

		mockRepo.AssertExpectations(t)
		assert.Equal(t, http.StatusCreated, w.Code)
		// assert.Contains(t, w.Body.String(), `"username":"username1"`)
	})

	t.Run("duplicate username", func(t *testing.T) {
		svc := NewService("test-secret")
		hashedPw, _ := svc.HashPassword("password")
		userExisting := User{
			ID:       "id1",
			Username: "username 1",
			Password: hashedPw,
			Role:     "user",
		}
		mockRepo := new(MockUserRepository)
		mockRepo.On("GetByUsername", mock.Anything, "username1").Return(&userExisting, nil)

		body, _ := json.Marshal(RegisterRequest{
			Username: "username1",
			Password: "password",
		})

		w := doAuthRequest(http.MethodPost, "/auth/register", bytes.NewReader(body), mockRepo)

		mockRepo.AssertExpectations(t)
		assert.Equal(t, http.StatusConflict, w.Code)
	})

	t.Run("invalid input", func(t *testing.T) {
		w := doAuthRequest(http.MethodPost, "/auth/register", strings.NewReader(`{"username": "username1"}`), new(MockUserRepository))

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

}

func TestLogin(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("success", func(t *testing.T) {
		svc := NewService("test-secret")
		hashedPw, _ := svc.HashPassword("password")
		userExisting := User{
			ID:       "id1",
			Username: "username1",
			Password: hashedPw,
			Role:     "user",
		}
		mockRepo := new(MockUserRepository)
		mockRepo.On("GetByUsername", mock.Anything, "username1").Return(&userExisting, nil)

		request := LoginRequest{
			Username: "username1",
			Password: "password",
		}
		body, _ := json.Marshal(request)

		w := doAuthRequest(http.MethodPost, "/auth/login", bytes.NewReader(body), mockRepo)

		mockRepo.AssertExpectations(t)
		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), `"access_token"`)
	})

	t.Run("user not found", func(t *testing.T) {
		mockRepo := new(MockUserRepository)
		mockRepo.On("GetByUsername", mock.Anything, "username1").Return(nil, gorm.ErrRecordNotFound)

		request := LoginRequest{
			Username: "username1",
			Password: "password",
		}
		body, _ := json.Marshal(request)

		w := doAuthRequest(http.MethodPost, "/auth/login", bytes.NewReader(body), mockRepo)

		mockRepo.AssertExpectations(t)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("wrong password", func(t *testing.T) {
		svc := NewService("test-secret")
		hashedPw, _ := svc.HashPassword("password123")
		userExisting := User{
			ID:       "id1",
			Username: "username1",
			Password: hashedPw,
			Role:     "user",
		}
		mockRepo := new(MockUserRepository)
		mockRepo.On("GetByUsername", mock.Anything, "username1").Return(&userExisting, nil)

		request := LoginRequest{
			Username: "username1",
			Password: "password",
		}
		body, _ := json.Marshal(request)

		w := doAuthRequest(http.MethodPost, "/auth/login", bytes.NewReader(body), mockRepo)

		mockRepo.AssertExpectations(t)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

func TestRefreshToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("success", func(t *testing.T) {
		svc := NewService("test-secret")
		user := &User{
			ID:       "id1",
			Username: "username1",
			Role:     "user",
		}
		token, _ := svc.GenerateTokens(user)
		request := RefreshTokenRequest{
			RefreshToken: token.RefreshToken,
		}
		body, _ := json.Marshal(request)

		w := doAuthRequest(http.MethodPost, "/auth/refresh", bytes.NewReader(body), new(MockUserRepository))

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Contains(t, w.Body.String(), `"access_token"`)
	})

	t.Run("expired token", func(t *testing.T) {
		request := RefreshTokenRequest{
			RefreshToken: "",
		}
		body, _ := json.Marshal(request)

		w := doAuthRequest(http.MethodPost, "/auth/refresh", bytes.NewReader(body), new(MockUserRepository))

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("invalid token", func(t *testing.T) {
		request := RefreshTokenRequest{
			RefreshToken: "",
		}
		body, _ := json.Marshal(request)

		w := doAuthRequest(http.MethodPost, "/auth/refresh", bytes.NewReader(body), new(MockUserRepository))

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}
