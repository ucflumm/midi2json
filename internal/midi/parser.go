package midi

import (
	"bytes"
	"fmt"
	"gitlab.com/gomidi/midi/v2/smf"
)

// ParsedMIDI wraps the parsed SMF and a track reader from the gomidi library.
// This structure isolates the library from the rest of the application.
type ParsedMIDI struct {
	SMF          *smf.SMF
	TracksReader *smf.TracksReader
}

// ParseMIDI parses raw MIDI bytes and returns a ParsedMIDI adapter wrapper.
func ParseMIDI(data []byte) (*ParsedMIDI, error) {
	// Parse general MIDI metadata (header, tracks list, time format)
	s, err := smf.ReadFrom(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("failed to parse SMF structure: %w", err)
	}

	// Setup chronological track reader for interleaved event traversal
	tr := smf.ReadTracksFrom(bytes.NewReader(data))

	return &ParsedMIDI{
		SMF:          s,
		TracksReader: tr,
	}, nil
}
