package main

import (
	"log"
	"os"

	"campus-orbit/config"
	"campus-orbit/handlers"
	"campus-orbit/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	config.ConnectMongo()
	go handlers.StartNotificationScheduler()
	// make uploads folder
	if err := handlers.EnsureUploadsDir(); err != nil {
		log.Fatal("❌ Could not create uploads directory:", err)
	}

	r := gin.Default()

	// CORS
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// serve uploaded pdf files
	r.Static("/uploads", "./uploads")

	routes.RegisterRoutes(r)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8000"
	}

	log.Println("✅ Server running on http://localhost:" + port)
	r.Run(":" + port)
}
