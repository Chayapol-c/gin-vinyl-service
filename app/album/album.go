package album

import (
	"errors"
	"net/http"
	"strconv"

	"gin-vinyl-service/app/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Album struct {
	ID     string  `json:"id"`
	Title  string  `json:"title"`
	Artist string  `json:"artist"`
	Price  float64 `json:"price"`
}

type Handler struct {
	db *gorm.DB
}

func NewHandler(db *gorm.DB) *Handler {
	return &Handler{
		db: db,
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

	var total int64
	handler.db.Model(&AlbumStorage{}).Count(&total)

	albums := []AlbumStorage{}

	if err := handler.db.Order(sortBy + " " + order).Offset(offset).Limit(limit).Find(&albums).Error; err != nil {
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
		response.Fail(c, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		return
	}

	if err := handler.db.Create(&newAlbum).Error; err != nil {
		response.Fail(c, http.StatusInternalServerError, "ERROR", "cannot create")
		return
	}

	response.Created(c, newAlbum)
}

func (handler *Handler) GetAlbumByID(c *gin.Context) {
	id := c.Param("id")

	var album AlbumStorage

	if err := handler.db.Where("id = ?", id).First(&album).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Fail(c, http.StatusNotFound, "NOT_FOUND", "album not found")
			return
		}
		response.Fail(c, http.StatusInternalServerError, "ERROR", "database error")
		return
	}

	response.OK(c, album, nil)
}
