# Piano LED Light Bar Backend (piano-light-server)

This is a clean, modular, and containerised Go backend service for a **Piano LED Learning Light Bar**. It parses Standard MIDI Files (.mid/.midi), runs heuristics to separate right-clef and left-clef hand events, and formats them into a simplified note-event JSON format. 

It is designed to serve high-performance JSON payloads to clients, specifically ESP32 microcontrollers mounted over an 88-key piano keyboard (mapping MIDI notes 21 to 108 to physical LED groups).

---

## 🛠️ Technology Stack
* **Language:** Go 1.25 (Modern Go toolchain)
* **HTTP Framework:** Gin (High performance REST routing)
* **MIDI Library:** `gitlab.com/gomidi/midi/v2` (Robust, zero-dependency, SMF parsing & timing)
* **Containerisation:** Docker & Docker Compose
* **Storage:** Persistent Local Filesystem (No external database required)

---

## 📁 Filesystem & Storage Layout

We use a local `data/` directory mapped as a Docker volume:
```
data/
├── uploads/
│   └── [original-uploaded-files].mid
└── songs/
    └── {song_id}/
        ├── metadata.json       # Structural metadata, tracks count, durations
        ├── events.json         # Complete parsed event list (JSON)
        └── source.mid          # Copy of original MIDI for self-contained portability
```

---

## 🎹 Music Model Heuristics

1. **88-Key Range Filtering:** MIDI notes $< 21$ (A0) or $> 108$ (C8) are ignored for physical light bar compatibility.
2. **Percussion Exclusion:** MIDI Channel 10 (0-indexed channel 9) events are skipped automatically.
3. **Note Off Unification:** `note_on` events with a velocity of `0` are converted and unified into `note_off`.
4. **Interleaved Chronological Traversal:** Timing delta-ticks are converted into absolute time in milliseconds (`time_ms`), natively managing tempo changes across tracks.
5. **Left/Right Hand Inference:**
   * **Layer 1 (Track Names):** Searches track names for obvious keywords (case-insensitive):
     * `"right"`, `"rh"`, `"treble"`, `"melody"` $\rightarrow$ Right Hand
     * `"left"`, `"lh"`, `"bass"` $\rightarrow$ Left Hand
   * **Layer 2 (Average Pitch):** If exactly two tracks contain notes and both are unidentified, it compares their calculated average pitch:
     * Higher average pitch $\rightarrow$ Right Hand
     * Lower average pitch $\rightarrow$ Left Hand
   * **Manual Override Hook:** Built-in code interface in `converter.ConvertMIDI` allows you to inject explicit track-to-hand mappings, bypassing automated heuristics.

---

## 🚀 Setup & Execution

### Running with Docker Compose (Recommended)
You can boot the application instantly on port `8080` with a single command:
```bash
docker compose up --build -d
```
This automatically mounts the local folder `./data` as a volume in the container, meaning your uploaded songs persist between container updates.

### Running & Building Locally
If you have the Go SDK installed:
```bash
go run cmd/server/main.go
```

### Running Automated Tests
To run unit tests (including the tempo-change timing fixture and hand heuristics) inside Docker:
```bash
docker run --rm -v "${PWD}:/app" -w /app golang:latest go test -v ./...
```

---

## 🔌 API Endpoints Reference

### 1. Health Status
* **Endpoint:** `GET /health`
* **Response:**
  ```json
  {
    "status": "ok"
  }
  ```

### 2. Upload Song (Multipart Form)
* **Endpoint:** `POST /api/songs`
* **Form Field:** `file` (Supports `.mid` or `.midi`)
* **Response:**
  ```json
  {
    "id": "river-flows-in-you-7c2a8f9b",
    "title": "River Flows In You",
    "source_filename": "river.mid",
    "duration_ms": 182000,
    "ticks_per_beat": 480,
    "tempo_bpm": 120,
    "tracks": [
      {
        "id": 0,
        "name": "Right Hand",
        "channel": 0,
        "part": "right",
        "note_count": 482,
        "avg_pitch": 72.4
      },
      {
        "id": 1,
        "name": "Left Hand",
        "channel": 0,
        "part": "left",
        "note_count": 210,
        "avg_pitch": 45.1
      }
    ]
  }
  ```

### 3. List Songs
* **Endpoint:** `GET /api/songs`
* **Response:** List of metadata elements (similar to the upload response, excluding events list).

### 4. Get Song Metadata
* **Endpoint:** `GET /api/songs/:id`
* **Response:** Structural metadata elements.

### 5. Get Song Tracks
* **Endpoint:** `GET /api/songs/:id/tracks`
* **Response:** Array of track objects indicating track name, notes count, average pitch, and inferred part.

### 6. Get Song Events (Filtered)
* **Endpoint:** `GET /api/songs/:id/events`
* **Query Parameters:**
  * `hand`: `both` | `right` | `left` | `unknown` | `all`
  * `tracks`: Comma-separated indices (e.g. `tracks=0,2`)
* **Response:** Full metadata and events list.
  ```json
  {
    "id": "river-flows-in-you-7c2a8f9b",
    "title": "River Flows In You",
    "source_filename": "river.mid",
    "duration_ms": 182000,
    "ticks_per_beat": 480,
    "tempo_bpm": 120,
    "tracks": [...],
    "events": [
      {
        "time_ms": 0,
        "type": "note_on",
        "note": 60,
        "velocity": 90,
        "track": 0,
        "channel": 0,
        "part": "right"
      },
      {
        "time_ms": 500,
        "type": "note_off",
        "note": 60,
        "velocity": 0,
        "track": 0,
        "channel": 0,
        "part": "right"
      }
    ]
  }
  ```

### 7. Get ESP32 Compact Playload (First-Class Endpoint)
* **Endpoint:** `GET /api/songs/:id/esp32`
* **Query Parameters:** Supports identical `hand` and `tracks` filters as `/events`.
* **Response:** Minimal array format for microcontrollers.
  ```json
  {
    "id": "river-flows-in-you-7c2a8f9b",
    "duration_ms": 182000,
    "events": [
      [0, 1, 60, 90, 1],
      [500, 0, 60, 0, 1]
    ]
  }
  ```
  *Event Array Format:* `[time_ms, type, note, velocity, part]`
  * `type`: `1` = `note_on`, `0` = `note_off`
  * `part`: `0` = `unknown`, `1` = `right`, `2` = `left`

### 8. Delete Song
* **Endpoint:** `DELETE /api/songs/:id`
* **Response:** Removes all filesystem footprints (including original uploads and converted JSON folders).

---

## 🧪 Verification via Curl

Here are ready-to-use `curl` snippets to interact with the API:

```bash
# 1. Check health
curl http://localhost:8080/health

# 2. Upload a MIDI file (replace path with your MIDI file)
curl -F "file=@c:/path/to/song.mid" http://localhost:8080/api/songs

# 3. List all uploaded songs
curl http://localhost:8080/api/songs

# 4. Get full song events (both hands)
curl http://localhost:8080/api/songs/{id}/events

# 5. Get right-hand only events
curl "http://localhost:8080/api/songs/{id}/events?hand=right"

# 6. Get left-hand only events on track 1
curl "http://localhost:8080/api/songs/{id}/events?hand=left&tracks=1"

# 7. Stream compact payload to the ESP32
curl http://localhost:8080/api/songs/{id}/esp32

# 8. Delete song
curl -X DELETE http://localhost:8080/api/songs/{id}
```

---

## 🌐 Scope Boundaries
*Intentionally Out of Scope:* DNS configuration, TLS termination, reverse proxying, production networking, and orchestration deployment settings. These should be resolved at the network infrastructure/gateway layers according to your host deployment environments.
