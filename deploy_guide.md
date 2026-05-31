# Deployment Guide - piano-light-server

This guide provides step-by-step instructions for building, running, and exposing the containerised `piano-light-server` backend and HTMX dashboard in a server environment.

---

## 📋 Prerequisites
Ensure your target host has the following installed:
* **Docker** (Engine version 20.10+ / Compose schema version 3+)
* **git** (optional, for pulling repositories)

---

## 🛠️ Step-by-Step Deployment

### 1. Transfer Project Files
Copy or clone the following files to your deployment host:
```
piano-light-server/
├── cmd/
├── internal/
├── web/
├── Dockerfile
├── docker-compose.yml
├── go.mod
└── go.sum
```

### 2. Run with Docker Compose
Navigate to the root directory containing `docker-compose.yml` and run:
```bash
# Build the statically linked multi-stage container and start it detached (in the background)
docker compose up --build -d
```
*Docker will automatically create the `./data` directory in your host workspace for persistent storage.*

### 3. Verify Container Status
Check that the container is healthy and running:
```bash
# List running compose services
docker compose ps

# Check the standard health endpoint from the host shell
curl http://localhost:8080/health
```
*Expected health response:* `{"status":"ok"}`

### 4. Monitor Live Container Logs
To watch the Gin router outputs, uploads, and server heuristics in real-time:
```bash
docker compose logs -f piano-light-server
```

---

## 💾 Storage Volume Persistence
The service persists all converted files in the `/app/data` folder inside the container. 

Our `docker-compose.yml` binds this directory to the host filesystem `./data` folder. You can easily back up, transfer, or clear uploaded songs by managing the host directories:
* **`./data/uploads/`**: Houses original uploaded `.mid` and `.midi` files.
* **`./data/songs/`**: Holds generated JSON folders and structural metadata.

### Permission Fixes (Linux Hosts)
On certain Linux deployment environments (like Ubuntu or Debian servers), Docker volume mounts can sometimes trigger folder permission conflicts. If you see file write failures in the container logs, run the following on your host:
```bash
# Grant read/write/execute permissions to the storage volume
sudo chmod -R 775 data
sudo chown -R 1000:1000 data
```

---

## 🔒 Exposure & Reverse Proxies

The container internal server listens on port `8080`. Since CORS wildcards are already pre-configured inside `main.go`, client widgets or ESP32 microcontrollers can access JSON endpoints without browser origin blocks.

To expose the service securely under domain names or reverse proxy gateways:

### 1. Using Caddy (Recommended)
Caddy automatically handles HTTPS/TLS certificates:
```caddy
piano.yourdomain.com {
    reverse_proxy localhost:8080
}
```

### 2. Using Nginx
For traditional server deployments, insert this server block inside Nginx configurations:
```nginx
server {
    listen 80;
    server_name piano.yourdomain.com;

    # Expose the HTMX dashboard and the REST JSON endpoints
    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;

        # Disable buffering to allow streaming payloads if desired
        proxy_buffering off;
    }
}
```

---

## 🛑 Managing the Service

* **To stop the service:**
  ```bash
  docker compose down
  ```
* **To restart the service:**
  ```bash
  docker compose restart
  ```
* **To update codebase and rebuild:**
  ```bash
  git pull
  docker compose up --build -d
  ```
