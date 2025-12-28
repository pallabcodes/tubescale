.PHONY: run-gateway


run-gateway:
	cd services/api-gateway && go run cmd/server/main.go

run-metadata:
	cd services/metadata-service && go run cmd/server/main.go

run-upload:
	cd services/upload-service && go run cmd/server/main.go

run-transcoder:
	cd services/transcoder-service && go run cmd/worker/main.go

infra-up:
	docker-compose -f boot/docker-compose.yaml up -d

infra-down:
	docker-compose -f boot/docker-compose.yaml down

run-user:
	cd services/user-service && go run cmd/server/main.go

# Testing
test:
	cd pkg && go test -v -race ./...

test-coverage:
	cd pkg && go test -v -race -coverprofile=coverage.out ./... && go tool cover -html=coverage.out

# Linting
lint:
	golangci-lint run ./...

# Docker
docker-build:
	docker-compose -f boot/docker-compose.yaml build

docker-push:
	@echo "Use: docker push <image>"

# Kubernetes
k8s-apply:
	kubectl apply -f k8s/

k8s-delete:
	kubectl delete -f k8s/

# All services build check
build-all:
	cd pkg && go build ./...
	cd services/api-gateway && go build ./...
	cd services/metadata-service && go build ./...
	cd services/upload-service && go build ./...
	cd services/user-service && go build ./...
	cd services/transcoder-service && go build ./...
	@echo "✅ All services built successfully"

