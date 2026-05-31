# Stage 1: Build the Go binary
FROM golang:latest AS builder

WORKDIR /app

# Copy dependency manifests first to leverage Docker layer caching
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code
COPY . .

# Compile statically linked Go binary for Alpine compatibility, stripping debugging symbols
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o piano-light-server cmd/server/main.go

# Stage 2: Minimal runtime environment
FROM alpine:latest

# Install certificates and timezone data
RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

# Pre-create standard storage directories
RUN mkdir -p /app/data/uploads /app/data/songs

# Copy the compiled binary from the builder stage
COPY --from=builder /app/piano-light-server /app/piano-light-server

# Copy the web templates and static assets folder for server-rendered HTML UI
COPY --from=builder /app/web /app/web

# Expose port 8080
EXPOSE 8080

# Run the backend service
ENTRYPOINT ["/app/piano-light-server"]
