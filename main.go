package main

import (
	"gin-vinyl-service/app/album"
	"gin-vinyl-service/app/auth"
	"gin-vinyl-service/database"
	"gin-vinyl-service/middleware"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	router.Use(middleware.CORS())
	rps, burst := middleware.GetRateLimitFromEnv()
	router.Use(middleware.RateLimiter(rps, burst))
	router.Use(middleware.ErrorHandler())
	db, err := database.InitDB()
	if err != nil {
		panic("failed to connect database: " + err.Error())
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "dev-secret-change-in-production"
	}

	auth.RegisterRoutes(router, db, jwtSecret)

	authHandler := auth.NewHandler(auth.NewUserRepo(db), auth.NewService(jwtSecret))
	album.RegisterRoutes(router, db, authHandler)

	router.Run("localhost:8080")
}
