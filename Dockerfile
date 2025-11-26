# Build stage
FROM golang:1.23-alpine AS builder
WORKDIR /app
RUN apk add --no-cache git build-base

# Copy go.mod and go.sum
COPY go.mod go.sum ./
RUN go mod download

# Copy all source code
COPY . .

# Build binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o api-profile ./cmd/api

# Final stage
FROM alpine:3.18
WORKDIR /root/
RUN apk add --no-cache ca-certificates
COPY --from=builder /app/api-profile /api-profile
EXPOSE 8080

CMD ["/api-profile"]
