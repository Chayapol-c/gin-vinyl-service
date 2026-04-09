package album

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Album struct {
	ID     string  `json:"id"`
	Title  string  `json:"title"`
	Artist string  `json:"artist"`
	Price  float64 `json:"price"`
}

var albums = []Album{
	{ID: "1", Title: "Blue Train", Artist: "John Coltrane", Price: 56.99},
	{ID: "2", Title: "Jeru", Artist: "Gerry Mulligan", Price: 17.99},
	{ID: "3", Title: "Sarah Vaughan and Clifford Brown", Artist: "Sarah Vaughan", Price: 39.99},
}

type Handler struct {
	store []Album
}

func NewHandler() *Handler {
	return &Handler{
		store: albums,
	}
}

func (handler *Handler) GetAlbums(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, handler.store)
}

func (handler *Handler) PostAlbums(c *gin.Context) {
	var newAlbum Album

	if err := c.BindJSON(&newAlbum); err != nil {
		return
	}

	handler.store = append(handler.store, newAlbum)
	c.IndentedJSON(http.StatusCreated, newAlbum)
}

func (handler *Handler) GetAlbumByID(c *gin.Context) {
	id := c.Param("id")

	for _, a := range handler.store {
		if a.ID == id {
			c.IndentedJSON(http.StatusOK, a)
			return
		}
	}

	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "album not found"})
}
