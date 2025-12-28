# Build stage
FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.work go.work.sum ./
COPY pkg/ pkg/
COPY services/upload-service/ services/upload-service/
RUN cd services/upload-service && go build -o /upload-service ./cmd/server

# Runtime stage
FROM alpine:3.19
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /upload-service .
COPY services/upload-service/config/config.yaml ./config/
EXPOSE 3002
CMD ["./upload-service"]
