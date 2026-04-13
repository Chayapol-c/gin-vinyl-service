package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
)

func setupTestContext(method, path string, headers map[string]string) (*gin.Context, *httptest.ResponseRecorder) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	req := httptest.NewRequest(method, path, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	c.Request = req

	return c, w
}

func TestAuthenticate(t *testing.T) {

	t.Run("valid token", func(t *testing.T) {
		svc := NewService("test-secret")
		handler := NewHandler(new(MockUserRepository), svc)
		user := &User{ID: "1", Username: "test", Role: "user"}
		tokens, _ := svc.GenerateTokens(user)
		headers := map[string]string{"Authorization": "Bearer " + tokens.AccessToken}

		c, w := setupTestContext(http.MethodPost, "/test", headers)

		handler.Authenticate()(c)

		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("missing header", func(t *testing.T) {
		svc := NewService("test-secret")
		handler := NewHandler(new(MockUserRepository), svc)
		var headers = map[string]string{}

		c, w := setupTestContext(http.MethodPost, "/test", headers)

		handler.Authenticate()(c)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("invalid token", func(t *testing.T) {
		svc := NewService("test-secret")
		handler := NewHandler(new(MockUserRepository), svc)
		headers := map[string]string{"Authorization": "Bearer " + "invalid token"}

		c, w := setupTestContext(http.MethodPost, "/test", headers)

		handler.Authenticate()(c)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("expired token", func(t *testing.T) {
		svc := NewService("test-secret")
		handler := NewHandler(new(MockUserRepository), svc)
		user := &User{ID: "1", Username: "test", Role: "user"}
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
			UserID:   user.ID,
			Username: user.Username,
			Role:     user.Role,
			RegisteredClaims: jwt.RegisteredClaims{
				ExpiresAt: jwt.NewNumericDate(time.Now()),
			},
		})
		accessString, _ := token.SignedString(svc.jwtSecret)
		headers := map[string]string{"Authorization": "Bearer " + accessString}

		c, w := setupTestContext(http.MethodPost, "/test", headers)

		handler.Authenticate()(c)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("wrong prefix", func(t *testing.T) {
		svc := NewService("test-secret")
		handler := NewHandler(new(MockUserRepository), svc)
		user := &User{ID: "1", Username: "test", Role: "user"}
		tokens, _ := svc.GenerateTokens(user)
		headers := map[string]string{"Authorization": "Auth " + tokens.AccessToken}

		c, w := setupTestContext(http.MethodPost, "/test", headers)

		handler.Authenticate()(c)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

func TestRequireRoleAdmin(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("admin user", func(t *testing.T) {
		svc := NewService("test-secret")
		handler := NewHandler(new(MockUserRepository), svc)
		user := &User{ID: "1", Username: "test", Role: "admin"}
		tokens, _ := svc.GenerateTokens(user)
		headers := map[string]string{"Authorization": "Bearer " + tokens.AccessToken}

		c, w := setupTestContext(http.MethodPost, "/test", headers)

		handler.Authenticate()(c)
		handler.RequireRole("admin")(c)

		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("regular user", func(t *testing.T) {
		svc := NewService("test-secret")
		handler := NewHandler(new(MockUserRepository), svc)
		user := &User{ID: "1", Username: "test", Role: "admin"}
		tokens, _ := svc.GenerateTokens(user)
		headers := map[string]string{"Authorization": "Bearer " + tokens.AccessToken}

		c, w := setupTestContext(http.MethodPost, "/test", headers)

		handler.Authenticate()(c)
		handler.RequireRole("user")(c)

		assert.Equal(t, http.StatusForbidden, w.Code)
	})

	t.Run("no claims in context", func(t *testing.T) {
		svc := NewService("test-secret")
		handler := NewHandler(new(MockUserRepository), svc)
		user := &User{ID: "1", Username: "test", Role: "admin"}
		tokens, _ := svc.GenerateTokens(user)
		headers := map[string]string{"Authorization": "Bearer " + tokens.AccessToken}

		c, w := setupTestContext(http.MethodPost, "/test", headers)

		handler.RequireRole("admin")(c)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}
