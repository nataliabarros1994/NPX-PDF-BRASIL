# PDF Brasil API

Go backend for PDF Brasil SaaS platform.

## Tech Stack

| Component | Technology |
|-----------|------------|
| Framework | Fiber v2 |
| Database | PostgreSQL 16 |
| Cache | Redis 7 |
| Queue | Asynq |
| PDF Processing | pdfcpu, Ghostscript, Poppler |
| Auth | JWT (access + refresh tokens) |
| Payments | ASAAS (PIX, Card, Boleto) |

## Quick Start

### Prerequisites

- Go 1.22+
- Docker & Docker Compose
- pdfcpu, Ghostscript, Poppler (for PDF processing)

### 1. Start Infrastructure

```bash
# Core services only (postgres, redis)
docker-compose up -d

# Full development stack with observability
docker-compose --profile dev up -d
```

### 2. Run Migrations

```bash
for file in apps/api/migrations/*.sql; do
  docker exec -i pdfbrasil_postgres psql -U pdfbrasil -d pdfbrasil < "$file"
done
```

### 3. Start API Server

```bash
cd apps/api
go run ./cmd/server/main.go
```

### 4. Start Worker (separate terminal)

```bash
cd apps/api
go run ./cmd/worker/main.go
```

## Environment Variables

Create `.env` file in `apps/api/`:

```env
# Server
PORT=8080
ENV=development

# Database
DATABASE_URL=postgres://pdfbrasil:pdfbrasil_dev@localhost:5432/pdfbrasil?sslmode=disable

# Redis
REDIS_URL=redis://localhost:6379

# JWT
JWT_SECRET=your-secret-key-min-32-chars-long
JWT_ACCESS_EXPIRY=15m
JWT_REFRESH_EXPIRY=7d
JWT_ISSUER=pdf-brasil

# Storage
STORAGE_PATH=./uploads
MAX_FILE_SIZE=104857600

# ASAAS (Payments)
ASAAS_API_KEY=your-asaas-api-key
ASAAS_ENVIRONMENT=sandbox
```

## API Endpoints

### Health & Monitoring

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Simple health check |
| GET | `/api/v1/health` | Detailed health (postgres, redis) |
| GET | `/metrics` | Prometheus metrics |

### Authentication

| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/v1/auth/register` | Create new user |
| POST | `/api/v1/auth/login` | Login (returns JWT) |
| POST | `/api/v1/auth/logout` | Logout (blacklists token) |
| POST | `/api/v1/auth/refresh` | Refresh access token |

### Users

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/api/v1/users/me` | Required | Get current user |
| PATCH | `/api/v1/users/me/password` | Required | Update password |
| GET | `/api/v1/users/me/usage` | Required | Get usage stats |

### Files

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | `/api/v1/files/upload` | Optional | Upload file |
| GET | `/api/v1/files/:id` | Optional | Get file metadata |
| DELETE | `/api/v1/files/:id` | Optional | Delete file |
| GET | `/api/v1/downloads/:id` | Optional | Download file |

### PDF Tools

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | `/api/v1/tools/merge` | Optional | Merge PDFs |
| POST | `/api/v1/tools/split` | Optional | Split PDF |
| POST | `/api/v1/tools/compress` | Optional | Compress PDF |
| POST | `/api/v1/tools/rotate` | Optional | Rotate PDF |
| POST | `/api/v1/tools/pdf-to-image` | Optional | Convert PDF to images |
| POST | `/api/v1/tools/image-to-pdf` | Optional | Convert images to PDF |

### Jobs

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/api/v1/jobs/:id` | Optional | Get job status |
| DELETE | `/api/v1/jobs/:id` | Optional | Cancel job |
| GET | `/api/v1/jobs/` | Required | List user's jobs |

### Payments

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| POST | `/api/v1/payments/checkout` | Required | Create subscription |
| GET | `/api/v1/payments/subscription` | Required | Get subscription status |
| DELETE | `/api/v1/payments/subscription` | Required | Cancel subscription |
| POST | `/api/v1/payments/webhook` | Public | ASAAS webhook |

## Project Structure

```
apps/api/
├── cmd/
│   ├── server/main.go      # API server entrypoint
│   └── worker/main.go      # Asynq worker entrypoint
├── internal/
│   ├── cache/              # Redis client & operations
│   ├── config/             # Environment configuration
│   ├── database/           # PostgreSQL connection
│   ├── handler/            # HTTP handlers
│   │   └── tools/          # PDF tool handlers
│   ├── middleware/         # Fiber middlewares
│   ├── model/              # Data models
│   ├── queue/              # Asynq client
│   ├── repository/         # Database repositories
│   ├── response/           # Response helpers
│   ├── service/            # Business logic
│   │   ├── auth/           # Authentication
│   │   ├── payment/        # ASAAS integration
│   │   ├── pdf/            # PDF operations
│   │   └── usage/          # Usage tracking
│   ├── storage/            # File storage
│   ├── validator/          # Request validation
│   └── worker/             # Asynq task handlers
├── migrations/             # SQL migrations
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

## Security Features

### Authentication & Authorization
- JWT access tokens (15min expiry)
- Refresh token rotation (single-use)
- Token blacklisting on logout
- Password complexity requirements
- Account lockout after failed attempts

### Request Security
- Rate limiting (per IP and per user)
- Body size limits (per endpoint type)
- Request sanitization (XSS/injection prevention)
- Security headers (CSP, X-Frame-Options, etc.)
- CORS configuration

### Data Security
- File ownership verification (IDOR protection)
- Atomic quota enforcement (race condition prevention)
- Secure file storage with UUID filenames
- Automatic file expiration

### Security Scan Results
```
gosec:       0 issues
govulncheck: 0 vulnerabilities
```

## Observability Stack

Start with: `docker-compose --profile dev up -d`

### Services

| Service | Port | Purpose |
|---------|------|---------|
| Prometheus | 9091 | Metrics collection |
| Grafana | 3002 | Dashboards (admin/admin) |
| Jaeger | 16686 | Distributed tracing |
| Loki | 3100 | Log aggregation |
| Alertmanager | 9093 | Alert routing |
| OTel Collector | 4317/4318 | Telemetry routing |
| MailHog | 8025 | Email testing |

### Prometheus Metrics

The API exposes these custom metrics at `/metrics`:

**HTTP Metrics**
- `http_requests_total` - Total requests by method, path, status
- `http_request_duration_seconds` - Request latency histogram
- `http_requests_in_flight` - Current active requests

**Security Metrics**
- `auth_attempts_total` - Login attempts by result
- `account_lockouts_total` - Account lockouts
- `token_blacklist_total` - Tokens blacklisted
- `auth_revoked_token_attempts_total` - Revoked token usage
- `rate_limit_hits_total` - Rate limit triggers

**Business Metrics**
- `file_upload_total` - File uploads by status/type
- `file_upload_bytes` - Upload size histogram
- `jobs_total` - Jobs by type/status
- `job_processing_duration_seconds` - Job duration
- `payment_events_total` - Payment events
- `subscription_events_total` - Subscription changes
- `quota_exceeded_total` - Quota violations

### Grafana Dashboards

- **PDF Brasil** - Main application dashboard
- **PDF Brasil - Security Overview** - Security monitoring

### Alert Rules

| Category | Alerts |
|----------|--------|
| Security | BruteForce, TokenAbuse, MaliciousUploads |
| Critical | APIDown, HighErrorRate |
| Warning | RateLimitAbuse, QuotaExceeded |
| Business | LowConversion, HighChurn |

## Development

### Run Tests

```bash
go test ./...
```

### Run Linter

```bash
golangci-lint run
```

### Security Scan

```bash
# Static analysis
gosec ./...

# Vulnerability check
govulncheck ./...
```

### Build

```bash
# Build server
go build -o bin/server ./cmd/server

# Build worker
go build -o bin/worker ./cmd/worker
```

## Usage Limits

| Tier | Daily Ops | Max File Size | Files/Operation |
|------|-----------|---------------|-----------------|
| Free | 5 | 15 MB | 3 |
| Premium | Unlimited | 100 MB | 50 |

## License

Proprietary - StarQuest Marketing
