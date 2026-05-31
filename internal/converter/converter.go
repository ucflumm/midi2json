package converter

import (
	"fmt"
	"sort"
	"strings"

	"gitlab.com/gomidi/midi/v2/smf"
	"piano-light-server/internal/midi"
	"piano-light-server/internal/model"
)

// ConvertMIDI converts raw parsed MIDI into the unified model.SongEvents structure.
// It accepts manualOverrides (trackID -> "right"|"left"|"unknown") to explicitly assign track parts.
func ConvertMIDI(parsed *midi.ParsedMIDI, title string, sourceFilename string, manualOverrides map[int]string) (*model.SongEvents, error) {
	numTracks := int(parsed.SMF.NumTracks())
	tracks := make([]model.TrackInfo, numTracks)
	sumPitch := make([]float64, numTracks)

	// Initialize track metadata
	for i := 0; i < numTracks; i++ {
		tracks[i] = model.TrackInfo{
			ID:        i,
			Name:      fmt.Sprintf("Track %d", i),
			Channel:   0,
			Part:      "unknown",
			NoteCount: 0,
			AvgPitch:  0.0,
		}
	}

	var events []model.NoteEvent
	var tempoBPM float64 = 0.0

	// Chronological interleaved event traversal
	parsed.TracksReader.Do(func(ev smf.TrackEvent) {
		msg := ev.Event.Message
		trackID := ev.TrackNo

		if trackID < 0 || trackID >= numTracks {
			return // Safety check
		}

		// 1. Check for track name
		var trackName string
		if msg.GetMetaTrackName(&trackName) {
			tracks[trackID].Name = strings.TrimSpace(trackName)
		}

		// 2. Check for tempo change
		var bpm float64
		if msg.GetMetaTempo(&bpm) {
			if tempoBPM == 0 {
				tempoBPM = bpm
			}
		}

		// 3. Process note events
		var channel, key, velocity uint8
		isNote := false
		eventType := ""

		if msg.GetNoteOn(&channel, &key, &velocity) {
			isNote = true
			if velocity == 0 {
				eventType = "note_off"
			} else {
				eventType = "note_on"
			}
		} else if msg.GetNoteOff(&channel, &key, &velocity) {
			isNote = true
			eventType = "note_off"
		}

		if isNote {
			// Ignore percussion channel (Channel 9 in 0-indexed is MIDI Channel 10)
			if channel == 9 {
				return
			}

			// Ignore notes outside 88-key piano range (MIDI 21 to 108)
			if key < 21 || key > 108 {
				return
			}

			// Update track metadata channel and note statistics
			tracks[trackID].Channel = int(channel)
			if eventType == "note_on" {
				tracks[trackID].NoteCount++
				sumPitch[trackID] += float64(key)
			}

			noteEvent := model.NoteEvent{
				TimeMS:   uint32(ev.AbsMicroSeconds / 1000),
				Type:     eventType,
				Note:     key,
				Velocity: velocity,
				Track:    trackID,
				Channel:  int(channel),
				Part:     "unknown", // Assigned in the next phase
			}
			events = append(events, noteEvent)
		}
	})

	if err := parsed.TracksReader.Error(); err != nil {
		return nil, fmt.Errorf("error during chronological track parsing: %w", err)
	}

	// Calculate average pitch for note-containing tracks
	for i := 0; i < numTracks; i++ {
		if tracks[i].NoteCount > 0 {
			tracks[i].AvgPitch = sumPitch[i] / float64(tracks[i].NoteCount)
		}
	}

	// 4. Hand/Part Inference Phase
	// Layer 1: Apply manual overrides first, then obvious track names
	for i := 0; i < numTracks; i++ {
		// Try manual override first
		if part, ok := manualOverrides[i]; ok {
			tracks[i].Part = sanitizePart(part)
			continue
		}

		// Try keyword matching on track name
		inferred := InferHandFromTrackName(tracks[i].Name)
		if inferred != "unknown" {
			tracks[i].Part = inferred
		}
	}

	// Layer 2: Average Pitch Inference (if exactly two tracks have notes and both are unknown)
	var unknownNoteTrackIndices []int
	for i := 0; i < numTracks; i++ {
		if tracks[i].NoteCount > 0 && tracks[i].Part == "unknown" {
			unknownNoteTrackIndices = append(unknownNoteTrackIndices, i)
		}
	}

	if len(unknownNoteTrackIndices) == 2 {
		idxA := unknownNoteTrackIndices[0]
		idxB := unknownNoteTrackIndices[1]
		if tracks[idxA].AvgPitch > tracks[idxB].AvgPitch {
			tracks[idxA].Part = "right"
			tracks[idxB].Part = "left"
		} else if tracks[idxA].AvgPitch < tracks[idxB].AvgPitch {
			tracks[idxA].Part = "left"
			tracks[idxB].Part = "right"
		}
	}

	// 5. Propagate track hand assignment to note events
	for i := range events {
		tID := events[i].Track
		events[i].Part = tracks[tID].Part
	}

	// Ensure events are chronologically sorted (stabilizes same-timestamp order)
	sort.Slice(events, func(i, j int) bool {
		if events[i].TimeMS == events[j].TimeMS {
			// Put note_off before note_on for smooth LED transits
			if events[i].Type != events[j].Type {
				return events[i].Type == "note_off"
			}
			return events[i].Track < events[j].Track
		}
		return events[i].TimeMS < events[j].TimeMS
	})

	// Calculate final duration
	var durationMS uint32 = 0
	if len(events) > 0 {
		durationMS = events[len(events)-1].TimeMS
	}

	// Extract time resolution ticks per beat
	ticksPerBeat := 480
	if mt, ok := parsed.SMF.TimeFormat.(smf.MetricTicks); ok {
		ticksPerBeat = int(mt.Resolution())
	}

	if tempoBPM == 0.0 {
		tempoBPM = 120.0 // standard default
	}

	return &model.SongEvents{
		ID:             songIDFromTitle(title),
		Title:          title,
		SourceFilename: sourceFilename,
		DurationMS:     durationMS,
		TicksPerBeat:   ticksPerBeat,
		TempoBPM:       tempoBPM,
		Tracks:         tracks,
		Events:         events,
	}, nil
}

// InferHandFromTrackName looks for obvious keywords to assign a hand/part.
func InferHandFromTrackName(name string) string {
	lower := strings.ToLower(name)

	// Right hand indicators
	if strings.Contains(lower, "right") || strings.Contains(lower, "rh") ||
		strings.Contains(lower, "treble") || strings.Contains(lower, "melody") {
		return "right"
	}

	// Left hand indicators
	if strings.Contains(lower, "left") || strings.Contains(lower, "lh") ||
		strings.Contains(lower, "bass") {
		return "left"
	}

	return "unknown"
}

// FilterEventsByHand returns a subset of NoteEvents based on the requested hand part.
func FilterEventsByHand(events []model.NoteEvent, hand string) []model.NoteEvent {
	hand = strings.ToLower(strings.TrimSpace(hand))
	if hand == "" || hand == "all" || hand == "both" {
		return events
	}

	var filtered []model.NoteEvent
	for _, ev := range events {
		if ev.Part == hand {
			filtered = append(filtered, ev)
		}
	}
	return filtered
}

// FilterEventsByTracks returns events only belonging to the specified track IDs.
func FilterEventsByTracks(events []model.NoteEvent, trackIDs []int) []model.NoteEvent {
	if len(trackIDs) == 0 {
		return events
	}

	// Create lookup map
	trackMap := make(map[int]bool)
	for _, id := range trackIDs {
		trackMap[id] = true
	}

	var filtered []model.NoteEvent
	for _, ev := range events {
		if trackMap[ev.Track] {
			filtered = append(filtered, ev)
		}
	}
	return filtered
}

// ToESP32Song converts full SongEvents into a compact representation for microcontrollers.
func ToESP32Song(song *model.SongEvents) *model.ESP32Song {
	compactEvents := make([][]interface{}, len(song.Events))
	for i, ev := range song.Events {
		// Event type: 1 = note_on, 0 = note_off
		typeVal := 0
		if ev.Type == "note_on" {
			typeVal = 1
		}

		// Hand part: 0 = unknown, 1 = right, 2 = left
		partVal := 0
		if ev.Part == "right" {
			partVal = 1
		} else if ev.Part == "left" {
			partVal = 2
		}

		compactEvents[i] = []interface{}{
			ev.TimeMS,
			typeVal,
			ev.Note,
			ev.Velocity,
			partVal,
		}
	}

	return &model.ESP32Song{
		ID:         song.ID,
		DurationMS: song.DurationMS,
		Events:     compactEvents,
	}
}

// Helper: Sanitize part strings
func sanitizePart(part string) string {
	part = strings.ToLower(strings.TrimSpace(part))
	if part == "right" || part == "left" {
		return part
	}
	return "unknown"
}

// Helper: Generate song ID by slugifying title
func songIDFromTitle(title string) string {
	slug := strings.ToLower(title)
	slug = strings.ReplaceAll(slug, " ", "-")
	// Remove common punctuation
	var sb strings.Builder
	for _, r := range slug {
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
