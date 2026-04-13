package album

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"gin-vinyl-service/app/response"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"gorm.io/gorm"
)

type Handler struct {
	repo AlbumRepository
}

func NewHandler(repo AlbumRepository) *Handler {
	return &Handler{
		repo: repo,
	}
}

func (handler *Handler) GetAlbums(c *gin.Context) {

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	if limit > 100 {
		limit = 100
	}

	sortBy := c.DefaultQuery("sort", "title")
	allowedSort := map[string]bool{"title": true, "artist": true, "price": true}
	if !allowedSort[sortBy] {
		sortBy = "title"
	}

	order := c.DefaultQuery("order", "desc")
	if order != "asc" && order != "desc" {
		order = "desc"
	}

	albums := []AlbumStorage{}

	albums, total, err := handler.repo.GetAll(c.Request.Context(), offset, limit, sortBy, order)

	if err != nil {
		response.Fail(c, http.StatusInternalServerError, "ERROR", "failed to fetch albums")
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

			response.Fail(c, http.StatusBadRequest, "BAD_REQUEST", em)
			return
		}
		response.Fail(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		return
	}

	if err := handler.repo.Create(c.Request.Context(), &newAlbum); err != nil {
		response.Fail(c, http.StatusInternalServerError, "ERROR", "cannot create")
		return
	}

	response.Created(c, newAlbum)
}

func (handler *Handler) GetAlbumByID(c *gin.Context) {
	id := c.Param("id")

	album, err := handler.repo.GetByID(c.Request.Context(), id)

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Fail(c, http.StatusNotFound, "NOT_FOUND", "album not found")
			return
		}
		response.Fail(c, http.StatusInternalServerError, "ERROR", "database error")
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

			response.Fail(c, http.StatusBadRequest, "BAD_REQUEST", em)
			return
		}
		response.Fail(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		return
	}

	if err := h.repo.UpdateByID(c.Request.Context(), c.Param("id"), &newAlbum); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Fail(c, http.StatusNotFound, "NOT_FOUND", "album not found")
			return
		}

		response.Fail(c, http.StatusInternalServerError, "ERROR", "cannot update")
		return
	}

	response.OK(c, newAlbum, nil)
}

func (h *Handler) DeleteAlbum(c *gin.Context) {
	if err := h.repo.DeleteByID(c.Request.Context(), c.Param("id")); err != nil {
		response.Fail(c, http.StatusInternalServerError, "ERROR", "cannot delete")
		return
	}

	response.NoContent(c)
}
