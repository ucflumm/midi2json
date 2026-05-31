package ui

import (
	"bytes"
	"fmt"
	"html/template"
	"io"
	"log"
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

// UIHandlers binds filesystem storage to HTMX HTML-rendering controllers.
type UIHandlers struct {
	store *storage.FilesystemStorage
	tmpl  *template.Template
}

// NewUIHandlers creates a UIHandlers instance with both storage and parsed templates.
func NewUIHandlers(store *storage.FilesystemStorage, tmpl *template.Template) *UIHandlers {
	return &UIHandlers{
		store: store,
		tmpl:  tmpl,
	}
}

// Dashboard serves the main layout page shell, loading the list of existing songs.
func (h *UIHandlers) Dashboard(c *gin.Context) {
	songs, err := h.store.ListSongs()
	if err != nil {
		log.Printf("[UI] Error listing songs: %v", err)
		c.HTML(http.StatusOK, "layout.html", []model.SongMetadata{})
		return
	}
	c.HTML(http.StatusOK, "layout.html", songs)
}

// GetSongDetails returns the song_detail.html fragment for a specific song ID.
func (h *UIHandlers) GetSongDetails(c *gin.Context) {
	songID := c.Param("id")
	songEvents, err := h.store.GetSongEvents(songID)
	if err != nil {
		log.Printf("[UI] Error loading song '%s': %v", songID, err)
		// Return friendly storage API load error
		c.HTML(http.StatusOK, "alert.html", gin.H{
			"Type":    "danger",
			"Message": "⚠️ Storage/API load error: Failed to fetch requested song details.",
		})
		return
	}

	c.HTML(http.StatusOK, "song_detail.html", songEvents)
}

// UploadSong accepts a MIDI file, converts it, saves it, and does a dual-OOB swap:
// - Renders the new song's details in the main pane.
// - Swaps the sidebar song listing with the updated list.
func (h *UIHandlers) UploadSong(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		log.Printf("[UI] Upload form missing file: %v", err)
		c.HTML(http.StatusOK, "alert.html", gin.H{
			"Type":    "danger",
			"Message": "⚠️ Could not parse MIDI file. Upload was incomplete.",
		})
		return
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext != ".mid" && ext != ".midi" {
		c.HTML(http.StatusOK, "alert.html", gin.H{
			"Type":    "danger",
			"Message": "⚠️ Could not parse MIDI file. Only .mid and .midi files are supported.",
		})
		return
	}

	src, err := file.Open()
	if err != nil {
		log.Printf("[UI] Failed to open uploaded file: %v", err)
		c.HTML(http.StatusOK, "alert.html", gin.H{
			"Type":    "danger",
			"Message": "⚠️ Could not parse MIDI file. Failed to read stream.",
		})
		return
	}
	defer src.Close()

	midiData, err := io.ReadAll(src)
	if err != nil {
		log.Printf("[UI] Failed to read uploaded file: %v", err)
		c.HTML(http.StatusOK, "alert.html", gin.H{
			"Type":    "danger",
			"Message": "⚠️ Could not parse MIDI file. Read error.",
		})
		return
	}

	// Parse MIDI structures
	parsed, err := midi.ParseMIDI(midiData)
	if err != nil {
		log.Printf("[UI] Failed to parse MIDI data: %v", err)
		c.HTML(http.StatusOK, "alert.html", gin.H{
			"Type":    "danger",
			"Message": "⚠️ Could not parse MIDI file. Format is corrupt or invalid.",
		})
		return
	}

	title := strings.TrimSuffix(file.Filename, filepath.Ext(file.Filename))
	songID := fmt.Sprintf("%s-%s", slugify(title), uuid.New().String()[:8])

	// Convert parsed MIDI to song events
	songEvents, err := converter.ConvertMIDI(parsed, title, file.Filename, nil)
	if err != nil {
		log.Printf("[UI] Conversion error: %v", err)
		c.HTML(http.StatusOK, "alert.html", gin.H{
			"Type":    "danger",
			"Message": "⚠️ Could not parse MIDI file. Conversion heuristics failed.",
		})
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

	// Save to local filesystem storage
	if err := h.store.SaveSong(songID, file.Filename, midiData, &metadata, songEvents); err != nil {
		log.Printf("[UI] Storage save failure: %v", err)
		c.HTML(http.StatusOK, "alert.html", gin.H{
			"Type":    "danger",
			"Message": "⚠️ Storage/API load error: Failed to persist song artifacts.",
		})
		return
	}

	// -------------------------------------------------------------
	// Render OOB Multi-Pane Update:
	// - Execute song_detail.html to details buffer
	// - Execute songs_list.html to sidebar listing buffer
	// - Merge them so HTMX handles both swaps in a single request
	// -------------------------------------------------------------
	var detailBuf bytes.Buffer
	if err := h.tmpl.ExecuteTemplate(&detailBuf, "song_detail.html", songEvents); err != nil {
		log.Printf("[UI] Template render error (detail): %v", err)
		c.String(http.StatusInternalServerError, "Template execution error")
		return
	}

	songs, _ := h.store.ListSongs()
	var listBuf bytes.Buffer
	if err := h.tmpl.ExecuteTemplate(&listBuf, "songs_list.html", songs); err != nil {
		log.Printf("[UI] Template render error (list): %v", err)
		c.String(http.StatusInternalServerError, "Template execution error")
		return
	}

	// Dynamic Out-Of-Band (OOB) swap response compilation
	htmlResponse := detailBuf.String() + fmt.Sprintf(`<div id="sidebar-song-list" hx-swap-oob="true">%s</div>`, listBuf.String())
	
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(htmlResponse))
}

// GetEventsPreview applies filters (hand, tracks checkboxes) and returns the events_preview.html fragment.
func (h *UIHandlers) GetEventsPreview(c *gin.Context) {
	songID := c.Param("id")
	songEvents, err := h.store.GetSongEvents(songID)
	if err != nil {
		log.Printf("[UI] Error loading events preview for '%s': %v", songID, err)
		c.HTML(http.StatusOK, "alert.html", gin.H{
			"Type":    "danger",
			"Message": "⚠️ Storage/API load error: Failed to fetch events preview.",
		})
		return
	}

	// Read checkbox array values (QueryArray gathers multiple checkbox parameters like 'tracks=0&tracks=1')
	tracksArr := c.QueryArray("tracks")
	var trackIDs []int
	for _, tStr := range tracksArr {
		var id int
		if _, err := fmt.Sscanf(tStr, "%d", &id); err == nil {
			trackIDs = append(trackIDs, id)
		}
	}

	filteredEvents := songEvents.Events

	// Apply track filters
	if len(trackIDs) > 0 {
		filteredEvents = converter.FilterEventsByTracks(filteredEvents, trackIDs)
	}

	// Apply hand clef filters
	handParam := c.Query("hand")
	if handParam != "" {
		filteredEvents = converter.FilterEventsByHand(filteredEvents, handParam)
	}

	totalCount := len(filteredEvents)

	// Slice down to preview first 50 events
	previewEvents := filteredEvents
	if totalCount > 50 {
		previewEvents = filteredEvents[:50]
	}

	c.HTML(http.StatusOK, "events_preview.html", gin.H{
		"Events":     previewEvents,
		"TotalCount": totalCount,
	})
}

// DeleteSong removes the song files and executes a dual-OOB swap:
// - Wipes out details panel with a green success message.
// - Re-renders the updated sidebar listing.
func (h *UIHandlers) DeleteSong(c *gin.Context) {
	songID := c.Param("id")
	if err := h.store.DeleteSong(songID); err != nil {
		log.Printf("[UI] Failure deleting song '%s': %v", songID, err)
		c.HTML(http.StatusOK, "alert.html", gin.H{
			"Type":    "danger",
			"Message": "⚠️ Storage/API load error: Failed to delete song from disk.",
		})
		return
	}

	// Renders success green banner
	var alertBuf bytes.Buffer
	if err := h.tmpl.ExecuteTemplate(&alertBuf, "alert.html", gin.H{
		"Type":    "success",
		"Message": "🗑️ Song deleted successfully. Select or upload another song.",
	}); err != nil {
		c.String(http.StatusInternalServerError, "Template execution error")
		return
	}

	// Re-render sidebar song listing
	songs, _ := h.store.ListSongs()
	var listBuf bytes.Buffer
	_ = h.tmpl.ExecuteTemplate(&listBuf, "songs_list.html", songs)

	htmlResponse := alertBuf.String() + fmt.Sprintf(`<div id="sidebar-song-list" hx-swap-oob="true">%s</div>`, listBuf.String())

	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(htmlResponse))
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
