# Build stage
FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.work go.work.sum ./
COPY pkg/ pkg/
COPY services/metadata-service/ services/metadata-service/
RUN cd services/metadata-service && go build -o /metadata-service ./cmd/server

# Runtime stage
FROM alpine:3.19
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /metadata-service .
COPY services/metadata-service/config/config.yaml ./config/
EXPOSE 3001
CMD ["./metadata-service"]
