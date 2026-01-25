FROM golang:1.25.6-alpine AS builder

WORKDIR /build

# Download dependencies first for better layer caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /blob-cmp ./cmd/blob-cmp

# Runtime image
FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /blob-cmp /blob-cmp

USER 999:999
