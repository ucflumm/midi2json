package converter

import (
	"bytes"
	"testing"

	"gitlab.com/gomidi/midi/v2"
	"gitlab.com/gomidi/midi/v2/smf"
	localmidi "piano-light-server/internal/midi"
	"piano-light-server/internal/model"
)

// Helper: helper function to compile tracks into parsed midi bytes in memory
func createMockMIDI(timeFormat smf.TimeFormat, tracks ...smf.Track) []byte {
	s := smf.New()
	s.TimeFormat = timeFormat
	for _, tr := range tracks {
		s.Add(tr)
	}

	var buf bytes.Buffer
	_, err := s.WriteTo(&buf)
	if err != nil {
		panic(err)
	}
	return buf.Bytes()
}

func TestNoteRangeFiltering(t *testing.T) {
	// Create mock track with notes inside and outside the 21-108 range
	var tr smf.Track
	tr.Add(0, smf.MetaTrackSequenceName("piano"))
	tr.Add(0, midi.NoteOn(0, 15, 100))   // Too low (out of range)
	tr.Add(100, midi.NoteOn(0, 60, 100)) // Inside range (C4)
	tr.Add(100, midi.NoteOn(0, 110, 80)) // Too high (out of range)
	tr.Close(0)

	midiBytes := createMockMIDI(smf.MetricTicks(960), tr)
	parsed, err := localmidi.ParseMIDI(midiBytes)
	if err != nil {
		t.Fatalf("failed to parse MIDI: %v", err)
	}

	song, err := ConvertMIDI(parsed, "Test Song", "test.mid", nil)
	if err != nil {
		t.Fatalf("failed to convert MIDI: %v", err)
	}

	if len(song.Events) != 1 {
		t.Errorf("expected exactly 1 event, got %d", len(song.Events))
	}

	if song.Events[0].Note != 60 {
		t.Errorf("expected parsed note to be 60, got %d", song.Events[0].Note)
	}
}

func TestNoteOnVelocityZero(t *testing.T) {
	var tr smf.Track
	tr.Add(0, smf.MetaTrackSequenceName("piano"))
	tr.Add(0, midi.NoteOn(0, 60, 100))
	tr.Add(200, midi.NoteOn(0, 60, 0)) // velocity 0 -> should become note_off
	tr.Close(0)

	midiBytes := createMockMIDI(smf.MetricTicks(960), tr)
	parsed, err := localmidi.ParseMIDI(midiBytes)
	if err != nil {
		t.Fatalf("failed to parse MIDI: %v", err)
	}

	song, err := ConvertMIDI(parsed, "Test Song", "test.mid", nil)
	if err != nil {
		t.Fatalf("failed to convert: %v", err)
	}

	if len(song.Events) != 2 {
		t.Fatalf("expected 2 events, got %d", len(song.Events))
	}

	if song.Events[0].Type != "note_on" {
		t.Errorf("expected first event to be note_on, got %s", song.Events[0].Type)
	}

	if song.Events[1].Type != "note_off" {
		t.Errorf("expected second event to be note_off (velocity 0 note_on), got %s", song.Events[1].Type)
	}
}

func TestTrackNameHandInference(t *testing.T) {
	var tr1 smf.Track
	tr1.Add(0, smf.MetaTrackSequenceName("Treble Clef Right Hand"))
	tr1.Add(0, midi.NoteOn(0, 72, 100))
	tr1.Close(0)

	var tr2 smf.Track
	tr2.Add(0, smf.MetaTrackSequenceName("Bass LH"))
	tr2.Add(0, midi.NoteOn(0, 48, 100))
	tr2.Close(0)

	var tr3 smf.Track
	tr3.Add(0, smf.MetaTrackSequenceName("Percussion Track"))
	tr3.Add(0, midi.NoteOn(0, 60, 100))
	tr3.Close(0)

	midiBytes := createMockMIDI(smf.MetricTicks(960), tr1, tr2, tr3)
	parsed, err := localmidi.ParseMIDI(midiBytes)
	if err != nil {
		t.Fatalf("failed to parse: %v", err)
	}

	song, err := ConvertMIDI(parsed, "Test Hand Inference", "test.mid", nil)
	if err != nil {
		t.Fatalf("failed to convert: %v", err)
	}

	// Verify hand inferences on tracks
	if song.Tracks[0].Part != "right" {
		t.Errorf("expected track 0 part to be 'right', got %s", song.Tracks[0].Part)
	}
	if song.Tracks[1].Part != "left" {
		t.Errorf("expected track 1 part to be 'left', got %s", song.Tracks[1].Part)
	}
	if song.Tracks[2].Part != "unknown" {
		t.Errorf("expected track 2 part to be 'unknown', got %s", song.Tracks[2].Part)
	}

	// Verify hand propagated to events
	if song.Events[0].Part != "right" {
		t.Errorf("expected event 0 part to be 'right', got %s", song.Events[0].Part)
	}
	if song.Events[1].Part != "left" {
		t.Errorf("expected event 1 part to be 'left', got %s", song.Events[1].Part)
	}
}

func TestAveragePitchHandInference(t *testing.T) {
	// Setup two note-containing tracks with no obvious names (meaning they fall back to Average Pitch)
	var tr1 smf.Track
	tr1.Add(0, smf.MetaTrackSequenceName("High Track"))
	tr1.Add(0, midi.NoteOn(0, 72, 100)) // C5 (High avg pitch)
	tr1.Close(0)

	var tr2 smf.Track
	tr2.Add(0, smf.MetaTrackSequenceName("Low Track"))
	tr2.Add(0, midi.NoteOn(0, 48, 100)) // C3 (Low avg pitch)
	tr2.Close(0)

	midiBytes := createMockMIDI(smf.MetricTicks(960), tr1, tr2)
	parsed, err := localmidi.ParseMIDI(midiBytes)
	if err != nil {
		t.Fatalf("failed to parse: %v", err)
	}

	song, err := ConvertMIDI(parsed, "Test Avg Pitch", "test.mid", nil)
	if err != nil {
		t.Fatalf("failed to convert: %v", err)
	}

	// Because there are exactly two unknown note-containing tracks:
	// High Track (avg pitch 72) -> "right"
	// Low Track (avg pitch 48) -> "left"
	if song.Tracks[0].Part != "right" {
		t.Errorf("expected high average pitch track to be 'right', got %s", song.Tracks[0].Part)
	}
	if song.Tracks[1].Part != "left" {
		t.Errorf("expected low average pitch track to be 'left', got %s", song.Tracks[1].Part)
	}
}

func TestEventSorting(t *testing.T) {
	var tr1 smf.Track
	tr1.Add(0, smf.MetaTrackSequenceName("T1"))
	tr1.Add(200, midi.NoteOn(0, 60, 100))
	tr1.Add(100, midi.NoteOn(0, 62, 100))
	tr1.Close(0)

	var tr2 smf.Track
	tr2.Add(0, smf.MetaTrackSequenceName("T2"))
	tr2.Add(100, midi.NoteOn(0, 64, 100))
	tr2.Close(0)

	midiBytes := createMockMIDI(smf.MetricTicks(960), tr1, tr2)
	parsed, err := localmidi.ParseMIDI(midiBytes)
	if err != nil {
		t.Fatalf("failed to parse: %v", err)
	}

	song, err := ConvertMIDI(parsed, "Test Sort", "test.mid", nil)
	if err != nil {
		t.Fatalf("failed to convert: %v", err)
	}

	// Verify events are in strictly ascending order of TimeMS
	for i := 1; i < len(song.Events); i++ {
		if song.Events[i].TimeMS < song.Events[i-1].TimeMS {
			t.Errorf("events not sorted chronologically: event %d (time %d) is before event %d (time %d)", 
				i, song.Events[i].TimeMS, i-1, song.Events[i-1].TimeMS)
		}
	}
}

func TestFilteringFunctions(t *testing.T) {
	events := []model.NoteEvent{
		{TimeMS: 100, Note: 60, Track: 0, Part: "right"},
		{TimeMS: 200, Note: 62, Track: 1, Part: "left"},
		{TimeMS: 300, Note: 64, Track: 0, Part: "right"},
		{TimeMS: 400, Note: 65, Track: 2, Part: "unknown"},
	}

	// 1. Filter by Hand
	rightOnly := FilterEventsByHand(events, "right")
	if len(rightOnly) != 2 {
		t.Errorf("expected 2 right-hand events, got %d", len(rightOnly))
	}

	leftOnly := FilterEventsByHand(events, "left")
	if len(leftOnly) != 1 || leftOnly[0].Note != 62 {
		t.Errorf("expected left-hand event to be Note 62, got %+v", leftOnly)
	}

	// 2. Filter by Tracks
	tracksFilter := FilterEventsByTracks(events, []int{0, 2})
	if len(tracksFilter) != 3 {
		t.Errorf("expected 3 events from tracks 0 and 2, got %d", len(tracksFilter))
	}
	for _, ev := range tracksFilter {
		if ev.Track == 1 {
			t.Errorf("event from track 1 was not filtered out: %+v", ev)
		}
	}
}

func TestTempoChangeFixture(t *testing.T) {
	// Ticks per quarter note = 960.
	// At 120 BPM:
	// - 1 beat (960 ticks) takes exactly 500 ms (60000 / 120).
	// At 180 BPM:
	// - 1 beat (960 ticks) takes exactly 333.33 ms (60000 / 180).
	
	// Create track with tempo changes and note events:
	var tr smf.Track
	tr.Add(0, smf.MetaTrackSequenceName("melody"))
	
	// Setup initial tempo to 120 BPM
	tr.Add(0, smf.MetaTempo(120))
	tr.Add(0, midi.NoteOn(0, 60, 100)) // Note at tick 0 -> 0 ms
	
	// At tick 960 (after exactly 1 beat = 500 ms), change tempo to 180 BPM
	tr.Add(960, smf.MetaTempo(180))
	
	// At tick 1920 (after another 960 ticks under 180 BPM = 333.33 ms), trigger a note off
	tr.Add(960, midi.NoteOff(0, 60)) // Delta 960 ticks -> should be at 500 + 333.33 = 833 ms
	tr.Close(0)

	midiBytes := createMockMIDI(smf.MetricTicks(960), tr)
	parsed, err := localmidi.ParseMIDI(midiBytes)
	if err != nil {
		t.Fatalf("failed to parse: %v", err)
	}

	song, err := ConvertMIDI(parsed, "Tempo Change Song", "tempo.mid", nil)
	if err != nil {
		t.Fatalf("failed to convert: %v", err)
	}

	if len(song.Events) != 2 {
		t.Fatalf("expected 2 events, got %d", len(song.Events))
	}

	t0 := song.Events[0].TimeMS
	t1 := song.Events[1].TimeMS

	if t0 != 0 {
		t.Errorf("expected first event at 0ms, got %dms", t0)
	}

	// 500 ms + 333.33 ms = 833.33 ms -> rounded to 833 ms
	// Allow for small rounding variations (+/- 5ms)
	if t1 < 830 || t1 > 836 {
		t.Errorf("expected tempo boundary note event around 833ms, got %dms", t1)
	}
}

func TestCompactESP32Song(t *testing.T) {
	song := &model.SongEvents{
		ID:             "test-song",
		Title:          "Test Song",
		SourceFilename: "test.mid",
		DurationMS:     2000,
		Events: []model.NoteEvent{
			{TimeMS: 0, Type: "note_on", Note: 60, Velocity: 90, Track: 0, Part: "right"},
			{TimeMS: 500, Type: "note_off", Note: 60, Velocity: 0, Track: 0, Part: "right"},
			{TimeMS: 1000, Type: "note_on", Note: 48, Velocity: 80, Track: 1, Part: "left"},
			{TimeMS: 1500, Type: "note_off", Note: 48, Velocity: 0, Track: 1, Part: "left"},
			{TimeMS: 2000, Type: "note_on", Note: 64, Velocity: 70, Track: 2, Part: "unknown"},
		},
	}

	compact := ToESP32Song(song)

	if compact.ID != "test-song" {
		t.Errorf("expected compact ID to be 'test-song', got %s", compact.ID)
	}
	if compact.DurationMS != 2000 {
		t.Errorf("expected compact duration to be 2000, got %d", compact.DurationMS)
	}
	if len(compact.Events) != 5 {
		t.Fatalf("expected 5 events, got %d", len(compact.Events))
	}

	// Check shape of first event: [0, 1, 60, 90, 1]
	// shape: [time_ms, type, note, velocity, part]
	ev0 := compact.Events[0]
	if ev0[0].(uint32) != 0 || ev0[1].(int) != 1 || ev0[2].(uint8) != 60 || ev0[3].(uint8) != 90 || ev0[4].(int) != 1 {
		t.Errorf("event 0 format incorrect: %+v", ev0)
	}

	// Check shape of third event (left hand): [1000, 1, 48, 80, 2]
	ev2 := compact.Events[2]
	if ev2[0].(uint32) != 1000 || ev2[1].(int) != 1 || ev2[2].(uint8) != 48 || ev2[3].(uint8) != 80 || ev2[4].(int) != 2 {
		t.Errorf("event 2 format incorrect: %+v", ev2)
	}

	// Check shape of fifth event (unknown hand): [2000, 1, 64, 70, 0]
	ev4 := compact.Events[4]
	if ev4[0].(uint32) != 2000 || ev4[1].(int) != 1 || ev4[2].(uint8) != 64 || ev4[3].(uint8) != 70 || ev4[4].(int) != 0 {
		t.Errorf("event 4 format incorrect: %+v", ev4)
	}
}

func TestManualOverrideTrackPart(t *testing.T) {
	// Create two tracks with notes
	var tr1 smf.Track
	tr1.Add(0, smf.MetaTrackSequenceName("Some Track 1"))
	tr1.Add(0, midi.NoteOn(0, 60, 100))
	tr1.Close(0)

	var tr2 smf.Track
	tr2.Add(0, smf.MetaTrackSequenceName("Some Track 2"))
	tr2.Add(0, midi.NoteOn(0, 62, 100))
	tr2.Close(0)

	midiBytes := createMockMIDI(smf.MetricTicks(960), tr1, tr2)
	parsed, err := localmidi.ParseMIDI(midiBytes)
	if err != nil {
		t.Fatalf("failed to parse: %v", err)
	}

	// Apply manual overrides:
	// Track 0 -> "left"
	// Track 1 -> "right"
	// This overrides any naming or pitch inferences!
	overrides := map[int]string{
		0: "left",
		1: "right",
	}

	song, err := ConvertMIDI(parsed, "Override Song", "override.mid", overrides)
	if err != nil {
		t.Fatalf("failed to convert: %v", err)
	}

	if song.Tracks[0].Part != "left" {
		t.Errorf("expected track 0 to be 'left' via manual override, got %s", song.Tracks[0].Part)
	}
	if song.Tracks[1].Part != "right" {
		t.Errorf("expected track 1 to be 'right' via manual override, got %s", song.Tracks[1].Part)
	}
}
