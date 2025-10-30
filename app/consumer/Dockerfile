# --- Build stage ---
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Install OS dependencies
RUN apk add --no-cache git

# Copy go modules first for caching
COPY ../../go.mod go.sum ./
RUN go mod download

# Copy the rest and build
COPY ../.. .
RUN CGO_ENABLED=0 GOOS=linux go build -o tracker_consumer ./app/consumer/main.go

# --- Run stage ---
FROM alpine:3.19

WORKDIR /app

COPY --from=builder /app/tracker_consumer .
COPY ../../shared/config ../shared/config


CMD ["./tracker_consumer"]
