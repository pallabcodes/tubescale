# TubeScale - Google-Scale Video Streaming Platform

A production-grade, event-driven microservices platform for video streaming, designed as a reference implementation demonstrating **Google-Scale** architecture patterns.

## 🏗️ Architecture

```
┌──────────────────────────────────────────────────────────────────┐
│                         API Gateway                              │
│                    (Rate Limiting, Auth)                         │
└─────────┬─────────────────┬─────────────────┬────────────────────┘
          │                 │                 │
          ▼                 ▼                 ▼
┌─────────────────┐ ┌───────────────┐ ┌───────────────┐
│  Upload Service │ │Metadata Svc   │ │  User Service │
│  (Presigned URL)│ │(CRUD, DB)     │ │  (JWT Auth)   │
└────────┬────────┘ └───────────────┘ └───────────────┘
         │
         ▼ (Kafka: video.uploaded)
┌─────────────────────────────────────────────────────┐
│                    Redpanda (Kafka)                 │
└────────┬────────────────────────────────────────────┘
         │
    ┌────┴────┐
    ▼         ▼
┌────────┐ ┌──────────────┐
│Transcoder│ │ Moderation  │
│(FFmpeg) │ │  (Python)   │
└────────┘ └──────────────┘
```

## 🛠️ Tech Stack

| Component | Technology |
|-----------|------------|
| **Core Services** | Go 1.24+, Gin |
| **AI/Moderation** | Python 3.11, Kafka |
| **Message Broker** | Redpanda (Kafka-compatible) |
| **Database** | PostgreSQL 15 |
| **Object Storage** | MinIO (S3-compatible) |
| **Cache** | Redis 7 |

## 📁 Project Structure

```
TubeScale/
├── pkg/                    # Shared libraries
│   ├── config/             # Viper-based config loader
│   ├── logger/             # Zap logger wrapper
│   └── kafka/              # Kafka producer/consumer
├── services/
│   ├── api-gateway/        # Entry point, routing
│   ├── upload-service/     # Presigned URL generation
│   ├── metadata-service/   # Video metadata CRUD
│   ├── user-service/       # JWT authentication
│   ├── transcoder-service/ # FFmpeg HLS generation
│   └── moderation-service/ # Python AI content analysis
├── boot/
│   └── docker-compose.yaml # Local infrastructure
├── go.work                 # Go workspace
└── Makefile                # Build automation
```

## 🚀 Quick Start

### Prerequisites
- Go 1.24+
- Docker & Docker Compose
- FFmpeg (for transcoder)

### 1. Start Infrastructure
```bash
make infra-up
```

### 2. Run Services
```bash
# Terminal 1: API Gateway
make run-gateway

# Terminal 2: Metadata Service
make run-metadata

# Terminal 3: Upload Service
make run-upload

# Terminal 4: User Service
make run-user

# Terminal 5: Transcoder Worker
make run-transcoder
```

### 3. Test the Flow
```bash
# Register a user
curl -X POST http://localhost:3003/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}'

# Login
curl -X POST http://localhost:3003/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}'

# Request upload URL
curl -X POST http://localhost:3002/upload/request \
  -H "Content-Type: application/json" \
  -d '{"filename":"video.mp4"}'
```

## 📊 Service Ports

| Service | Port |
|---------|------|
| API Gateway | 3000 |
| Metadata Service | 3001 |
| Upload Service | 3002 |
| User Service | 3003 |
| PostgreSQL | 5433 |
| Redis | 6380 |
| MinIO | 9002 (API), 9003 (Console) |
| Redpanda Kafka | 19092 |

## 🔐 Security Features

- **JWT Authentication** - Token-based auth with configurable expiry
- **Password Hashing** - bcrypt with secure cost factor
- **Presigned URLs** - Time-limited upload URLs

## 📈 Key Patterns Demonstrated

1. **Event-Driven Architecture** - Kafka for async processing
2. **Worker Pool** - Transcoder service with graceful shutdown
3. **Clean Architecture** - Separation of concerns
4. **Shared Libraries** - Reusable `pkg/` modules
5. **Configuration Management** - Viper with env overrides

## License

MIT
