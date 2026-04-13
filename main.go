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

	album.RegisterRoutes(router, db)

	router.Run("localhost:8080")
}
