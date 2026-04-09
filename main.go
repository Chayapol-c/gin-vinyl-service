package main

import (
	"gin-vinyl-service/app/album"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()

	albumHandler := album.NewHandler()

	router.GET("/albums", albumHandler.GetAlbums)
	router.GET("/albums/:id", albumHandler.GetAlbumByID)
	router.POST("/albums", albumHandler.PostAlbums)

	router.Run("localhost:8080")
}
