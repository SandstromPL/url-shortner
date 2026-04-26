# ---- Build stage ----
# Use the full Go image to compile the binary
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Copy dependency files first (Docker layer caching)
# If only source files change, dependencies won't be re-downloaded
COPY go.mod go.sum ./
RUN go mod download

# Copy only the source needed for the build.
# This is clearer than a broad COPY . . and makes context issues easier to debug.
COPY cmd ./cmd
COPY internal ./internal
COPY migrations ./migrations
COPY README.md ./
COPY ARCHITECTURE.md ./

RUN test -d /app/cmd/server && go build -o server ./cmd/server

# ---- Run stage ----
# Use a tiny Alpine image — final image is ~15MB instead of ~1GB
FROM alpine:latest

WORKDIR /app

# Copy compiled binary and migrations from build stage
COPY --from=builder /app/server .
COPY --from=builder /app/migrations ./migrations

EXPOSE 8080

CMD ["./server"]
