package api

import (
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"piano-light-server/internal/converter"
	"piano-light-server/internal/midi"
	"piano-light-server/internal/model"
	"piano-light-server/internal/storage"
)

// APIHandlers holds references to the storage system.
type APIHandlers struct {
	store *storage.FilesystemStorage
}

// NewAPIHandlers creates an APIHandlers instance.
func NewAPIHandlers(store *storage.FilesystemStorage) *APIHandlers {
	return &APIHandlers{store: store}
}

// Health checks the service status.
func (h *APIHandlers) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}

// UploadSong accepts a MIDI file, parses it, and saves metadata & event representations.
func (h *APIHandlers) UploadSong(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Missing file in multipart form (key 'file')"})
		return
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext != ".mid" && ext != ".midi" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid file format. Only .mid and .midi are supported"})
		return
	}

	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to open uploaded file: %v", err)})
		return
	}
	defer src.Close()

	midiData, err := io.ReadAll(src)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to read uploaded file: %v", err)})
		return
	}

	// Parse MIDI structure and construct chronological tracks reader
	parsed, err := midi.ParseMIDI(midiData)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Invalid MIDI file content: %v", err)})
		return
	}

	// Construct clean title from filename
	title := strings.TrimSuffix(file.Filename, filepath.Ext(file.Filename))

	// Generate a unique song ID: slugified-title + 8 character unique suffix
	songID := fmt.Sprintf("%s-%s", slugify(title), uuid.New().String()[:8])

	// Convert parsed MIDI to song events
	songEvents, err := converter.ConvertMIDI(parsed, title, file.Filename, nil)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to convert MIDI events: %v", err)})
		return
	}
	songEvents.ID = songID

	// Extract metadata
	metadata := model.SongMetadata{
		ID:             songID,
		Title:          songEvents.Title,
		SourceFilename: songEvents.SourceFilename,
		DurationMS:     songEvents.DurationMS,
		TicksPerBeat:   songEvents.TicksPerBeat,
		TempoBPM:       songEvents.TempoBPM,
		Tracks:         songEvents.Tracks,
	}

	// Save all song representation files to filesystem storage
	if err := h.store.SaveSong(songID, file.Filename, midiData, &metadata, songEvents); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to persist song artifacts: %v", err)})
		return
	}

	c.JSON(http.StatusOK, metadata)
}

// ListSongs returns a list of all songs' metadata (no events).
func (h *APIHandlers) ListSongs(c *gin.Context) {
	songs, err := h.store.ListSongs()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to read songs: %v", err)})
		return
	}

	c.JSON(http.StatusOK, songs)
}

// GetSong returns metadata for a single song.
func (h *APIHandlers) GetSong(c *gin.Context) {
	songID := c.Param("id")
	metadata, err := h.store.GetSongMetadata(songID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf("Song '%s' not found", songID)})
		return
	}

	c.JSON(http.StatusOK, metadata)
}

// GetSongEvents returns the full event JSON list, applying hand and track filters.
func (h *APIHandlers) GetSongEvents(c *gin.Context) {
	songID := c.Param("id")
	songEvents, err := h.store.GetSongEvents(songID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf("Song '%s' not found", songID)})
		return
	}

	// Apply filtering based on query parameters
	filteredEvents := filterEventsFromQuery(songEvents.Events, c)

	// Return full schema with filtered events list
	c.JSON(http.StatusOK, model.SongEvents{
		ID:             songEvents.ID,
		Title:          songEvents.Title,
		SourceFilename: songEvents.SourceFilename,
		DurationMS:     songEvents.DurationMS,
		TicksPerBeat:   songEvents.TicksPerBeat,
		TempoBPM:       songEvents.TempoBPM,
		Tracks:         songEvents.Tracks,
		Events:         filteredEvents,
	})
}

// GetSongTracks returns track-specific details.
func (h *APIHandlers) GetSongTracks(c *gin.Context) {
	songID := c.Param("id")
	metadata, err := h.store.GetSongMetadata(songID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf("Song '%s' not found", songID)})
		return
	}

	c.JSON(http.StatusOK, metadata.Tracks)
}

// DeleteSong removes all stored artifacts for a song ID.
func (h *APIHandlers) DeleteSong(c *gin.Context) {
	songID := c.Param("id")
	if err := h.store.DeleteSong(songID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("Failed to delete song: %v", err)})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "deleted",
		"id":     songID,
	})
}

// GetESP32Song returns the compact array format, supporting hand/track filters.
func (h *APIHandlers) GetESP32Song(c *gin.Context) {
	songID := c.Param("id")
	songEvents, err := h.store.GetSongEvents(songID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf("Song '%s' not found", songID)})
		return
	}

	// Apply identical filtering to make the ESP32 endpoint even more dynamic!
	filteredEvents := filterEventsFromQuery(songEvents.Events, c)

	// Create temporary filtered song to pass to compact builder
	tempSong := &model.SongEvents{
		ID:             songEvents.ID,
		Title:          songEvents.Title,
		SourceFilename: songEvents.SourceFilename,
		DurationMS:     songEvents.DurationMS,
		TicksPerBeat:   songEvents.TicksPerBeat,
		TempoBPM:       songEvents.TempoBPM,
		Tracks:         songEvents.Tracks,
		Events:         filteredEvents,
	}

	compact := converter.ToESP32Song(tempSong)
	c.JSON(http.StatusOK, compact)
}

// Helper: parse query filters and apply to events slice
func filterEventsFromQuery(events []model.NoteEvent, c *gin.Context) []model.NoteEvent {
	// 1. Filter by track IDs
	tracksParam := c.Query("tracks")
	if tracksParam != "" {
		parts := strings.Split(tracksParam, ",")
		var trackIDs []int
		for _, p := range parts {
			var id int
			if _, err := fmt.Sscanf(p, "%d", &id); err == nil {
				trackIDs = append(trackIDs, id)
			}
		}
		events = converter.FilterEventsByTracks(events, trackIDs)
	}

	// 2. Filter by hand part
	handParam := c.Query("hand")
	if handParam != "" {
		events = converter.FilterEventsByHand(events, handParam)
	}

	return events
}

// Helper: Slugify title for readable IDs
func slugify(s string) string {
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, " ", "-")
	var sb strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			sb.WriteRune(r)
		}
	}
	res := sb.String()
	if res == "" {
		res = "song"
	}
	return res
}
