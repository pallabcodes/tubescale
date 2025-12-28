# Build stage
FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.work go.work.sum ./
COPY pkg/ pkg/
COPY services/transcoder-service/ services/transcoder-service/
RUN cd services/transcoder-service && go build -o /transcoder ./cmd/worker

# Runtime stage
FROM alpine:3.19
RUN apk --no-cache add ca-certificates ffmpeg
WORKDIR /app
COPY --from=builder /transcoder .
COPY services/transcoder-service/config/config.yaml ./config/
CMD ["./transcoder"]
