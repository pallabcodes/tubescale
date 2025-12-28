# Build stage
FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.work go.work.sum ./
COPY pkg/ pkg/
COPY services/api-gateway/ services/api-gateway/
RUN cd services/api-gateway && go build -o /api-gateway ./cmd/server

# Runtime stage
FROM alpine:3.19
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /api-gateway .
COPY services/api-gateway/config/config.yaml ./config/
EXPOSE 3000
CMD ["./api-gateway"]
