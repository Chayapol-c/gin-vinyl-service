package main

import (
	"gin-vinyl-service/app/album"
	"gin-vinyl-service/database"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	db, err := database.InitDB()
	if err != nil {
		panic("failed to connect database: " + err.Error())
	}
	db.AutoMigrate(&album.AlbumStorage{})

	albumHandler := album.NewHandler(album.NewAlbumRepo(db))

	router.GET("/albums", albumHandler.GetAlbums)
	router.GET("/albums/:id", albumHandler.GetAlbumByID)
	router.POST("/albums", albumHandler.PostAlbums)
	router.PUT("/albums/:id", albumHandler.UpdateAlbum)
	router.DELETE("/albums/:id", albumHandler.DeleteAlbum)

	router.Run("localhost:8080")
}
