package main

import (
	"gin-vinyl-service/app/album"
	"gin-vinyl-service/database"
	"gin-vinyl-service/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	router.Use(middleware.ErrorHandler())
	db, err := database.InitDB()
	if err != nil {
		panic("failed to connect database: " + err.Error())
	}
	db.AutoMigrate(&album.AlbumStorage{})

	album.RegisterRoutes(router, db)

	router.Run("localhost:8080")
}
