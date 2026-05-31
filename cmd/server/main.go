package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"piano-light-server/internal/api"
	"piano-light-server/internal/storage"
	"piano-light-server/internal/ui"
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

	// Compile Go HTML templates manually
	tmpl := template.Must(template.New("").Funcs(template.FuncMap{
		"formatDuration": func(ms uint32) string {
			secs := ms / 1000
			mins := secs / 60
			secs = secs % 60
			return fmt.Sprintf("%dm %02ds", mins, secs)
		},
	}).ParseGlob("web/templates/*.html"))

	// Set Gin to use these pre-compiled templates
	r.SetHTMLTemplate(tmpl)

	// Serve static asset files (app.css, htmx.min.js, app.js)
	r.Static("/static", "./web/static")

	// Initialize Handlers
	apiHandlers := api.NewAPIHandlers(store)
	uiHandlers := ui.NewUIHandlers(store, tmpl)

	// ==========================================
	// 🔌 REST API Routing Definitions
	// ==========================================
	r.GET("/health", apiHandlers.Health)
	r.POST("/api/songs", apiHandlers.UploadSong)
	r.GET("/api/songs", apiHandlers.ListSongs)
	r.GET("/api/songs/:id", apiHandlers.GetSong)
	r.DELETE("/api/songs/:id", apiHandlers.DeleteSong)
	
	r.GET("/api/songs/:id/events", apiHandlers.GetSongEvents)
	r.GET("/api/songs/:id/tracks", apiHandlers.GetSongTracks)
	r.GET("/api/songs/:id/esp32", apiHandlers.GetESP32Song)

	// ==========================================
	// 🖥️ Server-Rendered HTMX UI Routing Definitions
	// ==========================================
	r.GET("/ui", uiHandlers.Dashboard)
	r.POST("/ui/songs/upload", uiHandlers.UploadSong)
	r.GET("/ui/songs/:id", uiHandlers.GetSongDetails)
	r.GET("/ui/songs/:id/events-preview", uiHandlers.GetEventsPreview)
	r.DELETE("/ui/songs/:id", uiHandlers.DeleteSong)

	// Launch server
	log.Println("Listening on port :8080")
	log.Println("To open Dashboard, visit: http://localhost:8080/ui")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Server failed to run: %v", err)
	}
}
