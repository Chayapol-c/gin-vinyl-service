package album

import (
	"gin-vinyl-service/app/auth"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func RegisterRoutes(router *gin.Engine, db *gorm.DB, authHandler *auth.Handler) {
	repo := NewAlbumRepo(db)
	service := NewService(repo)
	handler := NewHandler(service)
	albums := router.Group("/albums")
	albums.Use(authHandler.Authenticate())
	{
		albums.GET("", handler.GetAlbums)
		albums.GET("/:id", handler.GetAlbumByID)
		albums.POST("", handler.PostAlbums)

		admin := albums.Group("")
		admin.Use(authHandler.RequireRole("admin"))
		{
			admin.PUT("/:id", handler.UpdateAlbum)
			admin.DELETE("/:id", handler.DeleteAlbum)
		}
	}
}
