# Piano LED Light Bar Backend (piano-light-server)

This is a clean, modular, and containerised Go backend service for a **Piano LED Learning Light Bar**. It parses Standard MIDI Files (.mid/.midi), runs heuristics to separate right-clef and left-clef hand events, and formats them into a simplified note-event JSON format. 

It also includes a **premium, responsive server-rendered HTMX Dashboard** built with Go `html/template` that lets you upload, inspect, filter, preview events, delete songs, and easily copy integration links!

---

## 🛠️ Technology Stack
* **Backend:** Go 1.25 (Modern Go toolchain)
* **HTTP Framework:** Gin (High performance REST routing & template serving)
* **Frontend Library:** [HTMX 1.9.12](https://htmx.org/) (Served locally offline, zero-build client)
* **Styling (CSS):** Vanilla CSS with modern cyberpunk Obsidian-Purple dark themes, glassmorphism, radial glow gradients, and micro-animations
* **MIDI Library:** `gitlab.com/gomidi/midi/v2` (Robust, zero-dependency, SMF parsing & timing)
* **Containerisation:** Docker & Docker Compose
* **Storage:** Persistent Local Filesystem (No external database required)

---

## 🖥️ Server-Rendered HTMX Dashboard (http://localhost:8080/ui)

The dashboard is accessible directly at **`http://localhost:8080/ui`** on any browser. It is fully server-rendered (no React, no Node.js container, no NPM compile step) and utilizes HTMX for a single-page application (SPA) experience:

1. **Sidebar Navigation:** Displays a list of all your uploaded songs with track counts and durations. Highlights the active song.
2. **MIDI File Upload:** An interactive drop-box area. Selecting a file instantly uploads, parses, saves, and updates the sidebar listing in place using **HTMX Out-Of-Band (OOB) swaps**, loading the details panel immediately without a full page reload!
3. **Track Analysis:** A clean tabular list of tracks featuring track name metadata, channels, note counts, average pitch, and inferred parts.
4. **Dynamic Filters:** You can toggle active track checkboxes or change the "Filter by Hand" dropdown. Modifying any controls instantly triggers an `hx-get` to dynamically rebuild and refresh the events preview stream below it.
5. **Live Events Preview:** Lists the first 50 filtered note-events in real time along with the absolute event count, color-coded by event type and clef/part badge.
6. **API Clipboard Panel:** Contains open links (`target="_blank"`) and customized "Copy URL" buttons for all integration endpoints. Clicking "Copy" appends the active browser origin (e.g. `http://localhost:8080`) to the path and provides green visual feedback ("✓ Copied!").
7. **Deletions:** Click "Delete Song" to purge the MIDI file and generated JSON folders from disk. HTMX clears the dashboard panel with a success notification and updates the sidebar listing OOB concurrently.

---

## 🧼 Friendly Reusable States & Safety Alerts

The UI is built to handle edge cases gracefully with distinct, stylized warning boxes:
* **No songs uploaded:** `"No songs uploaded yet. Upload a .mid or .midi file to get started."`
* **MIDI upload or parse failed:** `"Could not parse MIDI file. Format is corrupt or invalid."` (raw errors are safely logged server-side and kept hidden from users).
* **Song has no valid piano notes:** `"This song contains no valid 88-key piano notes in the standard range 21–108."`
* **All tracks unknown:** `"Could not confidently identify left and right hand tracks automatically. Use track filtering or manual inspection."`
* **Current filter returns zero events:** `"No events match the current track/hand filter."`
* **Song deleted:** `"Song deleted successfully. Select or upload another song."`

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

## 🚀 Setup & Execution

### Running with Docker Compose (Recommended)
You can boot the application instantly on port `8080` with a single command:
```bash
docker compose up --build -d
```
This automatically compiles the Go binary, mounts the local folder `./data` as a volume in the container, and copies the `web/` assets (templates & stylesheets) into the container directory.

**To open the dashboard:** Visit [http://localhost:8080/ui](http://localhost:8080/ui) in your browser!

### Running & Building Locally
If you have the Go SDK installed:
```bash
go run cmd/server/main.go
```

### Running Automated Tests
To run the Go unit tests (including the tempo-change timing fixture and hand heuristics) inside Docker:
```bash
docker run --rm -v "${PWD}:/app" -w /app golang:latest go test -v ./...
```

---

## 🔌 API Endpoints Reference

These raw JSON endpoints are ideal for feeding directly into your ESP32 controller or external widgets.

### 1. Health Status
* **Endpoint:** `GET /health`

### 2. Upload Song (Multipart Form)
* **Endpoint:** `POST /api/songs`
* **Form Field:** `file` (Supports `.mid` or `.midi`)

### 3. List Songs (Metadata Only)
* **Endpoint:** `GET /api/songs`

### 4. Get Song Metadata
* **Endpoint:** `GET /api/songs/:id`

### 5. Get Song Tracks
* **Endpoint:** `GET /api/songs/:id/tracks`

### 6. Get Song Events (Filtered JSON)
* **Endpoint:** `GET /api/songs/:id/events`
* **Query Parameters:**
  * `hand`: `both` | `right` | `left` | `unknown` | `all`
  * `tracks`: Comma-separated indices (e.g. `tracks=0,2`)

### 7. Get ESP32 Compact Payload (First-Class Endpoint)
* **Endpoint:** `GET /api/songs/:id/esp32`
* **Query Parameters:** Supports identical `hand` and `tracks` filters as `/events`.
* **Response:** Minimal array format to fit microcontrollers' constraints.
  *Event Array Format:* `[time_ms, type, note, velocity, part]`
  * `type`: `1` = `note_on`, `0` = `note_off`
  * `part`: `0` = `unknown`, `1` = `right`, `2` = `left`

### 8. Delete Song
* **Endpoint:** `DELETE /api/songs/:id`

---

## 🧪 Verification via Curl

Here are ready-to-use `curl` snippets to interact with the raw API:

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

# 6. Stream compact payload to the ESP32
curl http://localhost:8080/api/songs/{id}/esp32
```

---

## 🌐 Scope Boundaries
*Intentionally Out of Scope:* DNS configuration, TLS termination, reverse proxying, production networking, and orchestration deployment settings. These should be resolved at the network infrastructure/gateway layers according to your host deployment environments.
