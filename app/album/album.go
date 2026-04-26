package album

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	apperr "gin-vinyl-service/app/errors"
	"gin-vinyl-service/app/response"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"gorm.io/gorm"
)

type Handler struct {
	service AlbumService
}

func NewHandler(service AlbumService) *Handler {
	return &Handler{
		service: service,
	}
}

func (handler *Handler) GetAlbums(c *gin.Context) {

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	if limit > 100 {
		limit = 100
	}

	sortBy := c.DefaultQuery("sort", "title")
	allowedSort := map[string]bool{"title": true, "artist_id": true, "price": true}

	minPrice, _ := strconv.ParseFloat(c.DefaultQuery("min_price", "0"), 64)
	maxPrice, _ := strconv.ParseFloat(c.DefaultQuery("max_price", "0"), 64)
	title := c.Query("q")

	if !allowedSort[sortBy] {
		sortBy = "title"
	}

	order := c.DefaultQuery("order", "desc")
	if order != "asc" && order != "desc" {
		order = "desc"
	}

	albums := []AlbumStorage{}

	albums, total, err := handler.service.FindAll(c.Request.Context(), offset, limit, sortBy, order, title, minPrice, maxPrice)

	if err != nil {
		c.Error(apperr.NewAppError(http.StatusInternalServerError, "ERROR", "failed to fetch albums", err))
		return
	}

	response.OK(c, albums, &response.Meta{
		Page:    offset/limit + 1,
		PerPage: limit,
		Total:   int(total),
	})
}

func (handler *Handler) PostAlbums(c *gin.Context) {
	var newAlbum AlbumStorage

	if err := c.ShouldBindJSON(&newAlbum); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			var em string
			for _, fe := range ve {
				em += fmt.Sprintf("%v %v %v", fe.Field(), fe.Tag(), fe.Error())
			}

			c.Error(apperr.NewAppError(http.StatusBadRequest, "BAD_REQUEST", em, err))
			return
		}
		c.Error(apperr.NewAppError(http.StatusBadRequest, "BAD_REQUEST", "", err))
		return
	}

	if err := handler.service.Create(c.Request.Context(), &newAlbum); err != nil {
		c.Error(apperr.NewAppError(http.StatusInternalServerError, "ERROR", "cannot create", err))
		return
	}

	response.Created(c, newAlbum)
}

func (handler *Handler) GetAlbumByID(c *gin.Context) {
	id := c.Param("id")

	album, err := handler.service.FindByID(c.Request.Context(), id)

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.Error(apperr.NewAppError(http.StatusNotFound, "NOT_FOUND", "album not found", err))
			return
		}
		c.Error(apperr.NewAppError(http.StatusInternalServerError, "ERROR", "database error", err))
		return
	}

	response.OK(c, album, nil)
}

func (h *Handler) UpdateAlbum(c *gin.Context) {
	var newAlbum AlbumStorage

	if err := c.ShouldBindJSON(&newAlbum); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			var em string
			for _, fe := range ve {
				em += fmt.Sprintf("%v %v %v", fe.Field(), fe.Tag(), fe.Error())
			}

			c.Error(apperr.NewAppError(http.StatusBadRequest, "BAD_REQUEST", em, err))
			return
		}
		c.Error(apperr.NewAppError(http.StatusBadRequest, "BAD_REQUEST", "", err))
		return
	}

	if err := h.service.Update(c.Request.Context(), c.Param("id"), &newAlbum); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.Error(apperr.NewAppError(http.StatusNotFound, "NOT_FOUND", "album not found", err))
			return
		}

		c.Error(apperr.NewAppError(http.StatusInternalServerError, "ERROR", "cannot update", err))
		return
	}

	response.OK(c, newAlbum, nil)
}

func (h *Handler) DeleteAlbum(c *gin.Context) {
	if err := h.service.Delete(c.Request.Context(), c.Param("id")); err != nil {
		c.Error(apperr.NewAppError(http.StatusInternalServerError, "ERROR", "cannot delete", err))
		return
	}

	response.NoContent(c)
}
