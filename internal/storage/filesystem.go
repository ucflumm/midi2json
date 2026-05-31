package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"piano-light-server/internal/model"
)

// FilesystemStorage manages storage of MIDI and JSON files.
type FilesystemStorage struct {
	baseDir    string
	uploadsDir string
	songsDir   string
}

// NewFilesystemStorage creates and initializes storage directories.
func NewFilesystemStorage(baseDir string) (*FilesystemStorage, error) {
	uploadsDir := filepath.Join(baseDir, "uploads")
	songsDir := filepath.Join(baseDir, "songs")

	// Ensure directories exist
	if err := os.MkdirAll(uploadsDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create uploads dir: %w", err)
	}
	if err := os.MkdirAll(songsDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create songs dir: %w", err)
	}

	return &FilesystemStorage{
		baseDir:    baseDir,
		uploadsDir: uploadsDir,
		songsDir:   songsDir,
	}, nil
}

// SaveSong stores original MIDI, metadata JSON, and events JSON.
func (s *FilesystemStorage) SaveSong(songID string, originalFilename string, midiData []byte, metadata *model.SongMetadata, events *model.SongEvents) error {
	// 1. Save original to uploads
	uploadPath := filepath.Join(s.uploadsDir, originalFilename)
	if err := os.WriteFile(uploadPath, midiData, 0644); err != nil {
		return fmt.Errorf("failed to save midi to uploads: %w", err)
	}

	// 2. Create song folder
	songFolder := filepath.Join(s.songsDir, songID)
	if err := os.MkdirAll(songFolder, 0755); err != nil {
		return fmt.Errorf("failed to create song folder: %w", err)
	}

	// 3. Save copy as source.mid in song folder
	sourcePath := filepath.Join(songFolder, "source.mid")
	if err := os.WriteFile(sourcePath, midiData, 0644); err != nil {
		return fmt.Errorf("failed to save source.mid: %w", err)
	}

	// 4. Save metadata.json
	metadataPath := filepath.Join(songFolder, "metadata.json")
	metadataBytes, err := json.MarshalIndent(metadata, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}
	if err := os.WriteFile(metadataPath, metadataBytes, 0644); err != nil {
		return fmt.Errorf("failed to save metadata.json: %w", err)
	}

	// 5. Save events.json
	eventsPath := filepath.Join(songFolder, "events.json")
	eventsBytes, err := json.MarshalIndent(events, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal events: %w", err)
	}
	if err := os.WriteFile(eventsPath, eventsBytes, 0644); err != nil {
		return fmt.Errorf("failed to save events.json: %w", err)
	}

	return nil
}

// ListSongs retrieves metadata for all uploaded songs.
func (s *FilesystemStorage) ListSongs() ([]model.SongMetadata, error) {
	entries, err := os.ReadDir(s.songsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []model.SongMetadata{}, nil
		}
		return nil, fmt.Errorf("failed to read songs dir: %w", err)
	}

	var songs []model.SongMetadata
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		metadata, err := s.GetSongMetadata(entry.Name())
		if err != nil {
			// Skip corrupt or incomplete songs gracefully
			continue
		}
		songs = append(songs, *metadata)
	}

	return songs, nil
}

// GetSongMetadata retrieves the metadata of a single song.
func (s *FilesystemStorage) GetSongMetadata(songID string) (*model.SongMetadata, error) {
	metadataPath := filepath.Join(s.songsDir, songID, "metadata.json")
	bytes, err := os.ReadFile(metadataPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read metadata file: %w", err)
	}

	var metadata model.SongMetadata
	if err := json.Unmarshal(bytes, &metadata); err != nil {
		return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
	}

	return &metadata, nil
}

// GetSongEvents retrieves the complete events of a single song.
func (s *FilesystemStorage) GetSongEvents(songID string) (*model.SongEvents, error) {
	eventsPath := filepath.Join(s.songsDir, songID, "events.json")
	bytes, err := os.ReadFile(eventsPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read events file: %w", err)
	}

	var events model.SongEvents
	if err := json.Unmarshal(bytes, &events); err != nil {
		return nil, fmt.Errorf("failed to unmarshal events: %w", err)
	}

	return &events, nil
}

// DeleteSong deletes the song folder and the original upload file.
func (s *FilesystemStorage) DeleteSong(songID string) error {
	// Get metadata first to identify the original file name
	metadata, err := s.GetSongMetadata(songID)
	if err == nil && metadata.SourceFilename != "" {
		// Attempt to delete original MIDI file
		originalPath := filepath.Join(s.uploadsDir, metadata.SourceFilename)
		_ = os.Remove(originalPath) // Ignore error if already deleted
	}

	// Delete the song directory
	songFolder := filepath.Join(s.songsDir, songID)
	if err := os.RemoveAll(songFolder); err != nil {
		return fmt.Errorf("failed to delete song folder: %w", err)
	}

	return nil
}
