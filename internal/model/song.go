package model

// SongMetadata holds general song metadata, excluding events.
type SongMetadata struct {
	ID             string      `json:"id"`
	Title          string      `json:"title"`
	SourceFilename string      `json:"source_filename"`
	DurationMS     uint32      `json:"duration_ms"`
	TicksPerBeat   int         `json:"ticks_per_beat"`
	TempoBPM       float64     `json:"tempo_bpm"`
	Tracks         []TrackInfo `json:"tracks"`
}

// TrackInfo holds details about a specific MIDI track.
type TrackInfo struct {
	ID        int     `json:"id"`
	Name      string  `json:"name"`
	Channel   int     `json:"channel"`
	Part      string  `json:"part"` // right, left, unknown
	NoteCount int     `json:"note_count"`
	AvgPitch  float64 `json:"avg_pitch"`
}

// NoteEvent represents a single MIDI note on or note off event.
type NoteEvent struct {
	TimeMS   uint32 `json:"time_ms"`
	Type     string `json:"type"` // "note_on" or "note_off"
	Note     uint8  `json:"note"`
	Velocity uint8  `json:"velocity"`
	Track    int    `json:"track"`
	Channel  int    `json:"channel"`
	Part     string `json:"part"` // "right", "left", "unknown"
}

// SongEvents holds the complete song structure including events.
type SongEvents struct {
	ID             string      `json:"id"`
	Title          string      `json:"title"`
	SourceFilename string      `json:"source_filename"`
	DurationMS     uint32      `json:"duration_ms"`
	TicksPerBeat   int         `json:"ticks_per_beat"`
	TempoBPM       float64     `json:"tempo_bpm"`
	Tracks         []TrackInfo `json:"tracks"`
	Events         []NoteEvent `json:"events"`
}

// ESP32Song represents a highly compressed array-based event format for the ESP32 clients.
// Each event array has the shape: [time_ms, type, note, velocity, part]
// - type: 1 = note_on, 0 = note_off
// - part: 0 = unknown, 1 = right, 2 = left
type ESP32Song struct {
	ID         string          `json:"id"`
	DurationMS uint32          `json:"duration_ms"`
	Events     [][]interface{} `json:"events"`
}
