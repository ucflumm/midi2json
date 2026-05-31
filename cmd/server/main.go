package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"piano-light-server/internal/api"
	"piano-light-server/internal/storage"
)

// CORSMiddleware implements simple wildcard CORS headers for Web UI integration.
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

func main() {
	log.Println("Starting piano-light-server backend...")

	// Initialize local filesystem storage manager (using data/ directory)
	store, err := storage.NewFilesystemStorage("data")
	if err != nil {
		log.Fatalf("Failed to initialize storage: %v", err)
	}
	log.Println("Filesystem storage successfully initialized under './data'")

	// Setup Gin Engine
	r := gin.Default()

	// Apply robust CORS middleware
	r.Use(CORSMiddleware())

	// Initialize REST handlers
	handlers := api.NewAPIHandlers(store)

	// API Routing Definitions
	r.GET("/health", handlers.Health)
	
	r.POST("/api/songs", handlers.UploadSong)
	r.GET("/api/songs", handlers.ListSongs)
	r.GET("/api/songs/:id", handlers.GetSong)
	r.DELETE("/api/songs/:id", handlers.DeleteSong)
	
	r.GET("/api/songs/:id/events", handlers.GetSongEvents)
	r.GET("/api/songs/:id/tracks", handlers.GetSongTracks)
	r.GET("/api/songs/:id/esp32", handlers.GetESP32Song)

	log.Println("Listening on port :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Server failed to run: %v", err)
	}
}
