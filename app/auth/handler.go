package auth

import (
	"errors"
	apperr "gin-vinyl-service/app/errors"
	"gin-vinyl-service/app/response"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Handler struct {
	repo UserRepository
	svc  *Service
}

func NewHandler(repo UserRepository, svc *Service) *Handler {
	return &Handler{
		repo: repo,
		svc:  svc,
	}
}

func (h *Handler) Register(c *gin.Context) {
	var newUser RegisterRequest

	if err := c.ShouldBindJSON(&newUser); err != nil {
		c.Error(apperr.NewAppError(http.StatusBadRequest, "BAD_REQUEST", "", err))
		return
	}

	usr, err := h.repo.GetByUsername(c, newUser.Username)
	if err != nil {
		c.Error(apperr.NewAppError(http.StatusInternalServerError, "ERROR", "cannot get user by user name", err))
		return
	}

	if usr != nil {
		c.Error(apperr.NewAppError(http.StatusConflict, "CONFLICT", "user already exist", nil))
		return
	}

	hash, err := h.svc.HashPassword(newUser.Password)

	if err != nil {
		c.Error(apperr.NewAppError(http.StatusInternalServerError, "ERROR", "failed to hash password", err))
		return
	}

	user := User{
		ID:       uuid.New().String(),
		Username: newUser.Username,
		Password: hash,
		Role:     "user",
	}

	if err := h.repo.Create(c, &user); err != nil {
		c.Error(apperr.NewAppError(http.StatusInternalServerError, "ERROR", "cannot create user", err))
		return
	}

	token, err := h.svc.GenerateTokens(&user)

	if err != nil {
		c.Error(apperr.NewAppError(http.StatusInternalServerError, "ERROR", "cannot generate token", err))
		return
	}

	response.Created(c, token)
}

func (h *Handler) Login(c *gin.Context) {
	var loginRequest LoginRequest

	if err := c.ShouldBindJSON(&loginRequest); err != nil {
		c.Error(apperr.NewAppError(http.StatusBadRequest, "BAD_REQUEST", "", err))
		return
	}

	usr, err := h.repo.GetByUsername(c, loginRequest.Username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.Error(apperr.NewAppError(http.StatusUnauthorized, "UNAUTHORIZED", "invalid username or password", nil))
			return
		}

		c.Error(apperr.NewAppError(http.StatusInternalServerError, "ERROR", "database error", err))
		return
	}

	if ok := h.svc.CheckPassword(usr.Password, loginRequest.Password); !ok {
		c.Error(apperr.NewAppError(http.StatusUnauthorized, "UNAUTHORIZED", "Invalid username or password", nil))
		return
	}

	token, err := h.svc.GenerateTokens(usr)

	if err != nil {
		c.Error(apperr.NewAppError(http.StatusInternalServerError, "ERROR", "", err))
		return
	}

	response.OK(c, token, nil)
}

func (h *Handler) RefreshToken(c *gin.Context) {
	var refreshToken RefreshTokenRequest
	if err := c.ShouldBindJSON(&refreshToken); err != nil {
		c.Error(apperr.NewAppError(http.StatusBadRequest, "BAD_REQUEST", "", err))
		return
	}

	claims, err := h.svc.ParseRefreshToken(refreshToken.RefreshToken)
	if err != nil {
		c.Error(apperr.NewAppError(http.StatusUnauthorized, "UNAUTHORIZED", "invalid or expired refresh token", err))
		return
	}

	user := &User{
		ID:       claims.UserID,
		Username: claims.Username,
		Role:     claims.Role,
	}

	token, err := h.svc.GenerateTokens(user)

	if err != nil {
		c.Error(apperr.NewAppError(http.StatusInternalServerError, "ERROR", "", err))
		return
	}

	response.OK(c, token, nil)
}
