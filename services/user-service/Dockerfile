# Build stage
FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.work go.work.sum ./
COPY pkg/ pkg/
COPY services/user-service/ services/user-service/
RUN cd services/user-service && go build -o /user-service ./cmd/server

# Runtime stage
FROM alpine:3.19
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /user-service .
COPY services/user-service/config/config.yaml ./config/
EXPOSE 3003
CMD ["./user-service"]
