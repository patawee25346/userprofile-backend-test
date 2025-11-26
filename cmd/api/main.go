package main

import (
	"api-profile/internal/database"
	"api-profile/internal/models"
	"api-profile/internal/user"
	"log"
	"os"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	port := getEnv("SERVER_PORT", "8080")

	// Connect DB
	db, err := database.Connect()
	if err != nil {
		log.Fatalf("DB connection failed: %v", err)
	}

	if err := database.MigrateDB(db); err != nil {
		log.Fatalf("DB migration failed: %v", err)
	}

	// Auto migrate (optional)
	db.AutoMigrate(&models.User{}) // ใช้ GORM auto migrate

	// Init repository, service, handler
	repo := user.NewRepository(db)
	svc := user.NewService(repo)
	handler := user.NewHandler(svc)

	// Gin router
	r := gin.Default()

	// CORS middleware สำหรับ Angular frontend
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:4200"}, // Angular frontend URL
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// API routes
	api := r.Group("/api")
	{
		api.POST("/users", handler.Create)
		api.GET("/users", handler.List)
	}

	log.Printf("Server running at :%s", port)
	r.Run(":" + port)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
