package album

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterRoutes(router *gin.Engine, db *gorm.DB) {
	handler := NewHandler(NewAlbumRepo(db))
	albums := router.Group("/albums")
	{
		albums.GET("", handler.GetAlbums)
		albums.GET("/:id", handler.GetAlbumByID)
		albums.POST("", handler.PostAlbums)
		albums.PUT("/:id", handler.UpdateAlbum)
		albums.DELETE("/:id", handler.DeleteAlbum)
	}
}
