# ---- Build stage ----
FROM golang:1.27 AS builder

# Set up work dir
WORKDIR /app

# Enable Go modules
ENV CGO_ENABLED=0 GOOS=linux GOARCH=amd64

# Cache dependencies first
COPY go.mod go.sum ./
RUN go mod download

# golinq translates the queries to SQL before the build. It has to run in the
# builder, so install it for the builder's platform and not the target's.
RUN GOOS= GOARCH= go install github.com/The127/golinq/cmd/golinq@$(go list -m -f '{{.Version}}' github.com/The127/golinq)

# Copy source
COPY . .

# Build binary
RUN golinq build -o dockyard ./cmd/dockyard

# ---- Runtime stage ----
FROM alpine:3.24.4 AS runtime

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/dockyard /app/dockyard

# Expose port (adjust if needed)
EXPOSE 8080

# Run the server
CMD ["/app/dockyard"]
