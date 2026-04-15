package main

import (
	"context"
	"gin-vinyl-service/app/album"
	"gin-vinyl-service/app/auth"
	"gin-vinyl-service/database"
	"gin-vinyl-service/middleware"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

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

	srv := &http.Server{
		Addr:    "localhost:8080",
		Handler: router,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	log.Println("Server started on http://localhost:8080")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	sqlDB, err := db.DB()
	if err != nil {
		log.Printf("Failed to get database connection: %v", err)
	} else {
		defer sqlDB.Close()
	}

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exiting")
}
