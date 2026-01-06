# Tools Roadmap - PDF Brasil

> Full product roadmap based on iLovePDF feature set
> **Note:** NO mobile apps - web only to avoid Apple/Google fees

---

## iLovePDF Feature Parity Checklist

| iLovePDF Tool | PDF Brasil Status | Phase |
|---------------|-------------------|-------|
| Merge PDF | ✅ **DONE** | MVP |
| Split PDF | ✅ **DONE** | MVP |
| Compress PDF | ✅ **DONE** | MVP |
| PDF to JPG | ✅ **DONE** | MVP |
| JPG to PDF | ✅ **DONE** | MVP |
| Rotate PDF | ✅ **DONE** | MVP |
| Word to PDF | ✅ **DONE** | Phase 2 |
| Excel to PDF | ✅ **DONE** | Phase 2 |
| PowerPoint to PDF | ✅ **DONE** | Phase 2 |
| PDF to Word | ✅ **DONE** | Phase 2 |
| PDF to Excel | ✅ **DONE** | Phase 2 |
| PDF to PowerPoint | ✅ **DONE** | Phase 2 |
| Watermark | ✅ **DONE** | Phase 3 |
| Page Numbers | ✅ **DONE** | Phase 3 |
| Edit PDF | ✅ **DONE** | Phase 3 |
| Organize PDF | ✅ **DONE** | Phase 3 |
| Crop PDF | ✅ **DONE** | Phase 3 |
| Protect PDF | ✅ **DONE** | Phase 4 |
| Unlock PDF | ✅ **DONE** | Phase 4 |
| Sign PDF | ✅ **DONE** | Phase 4 |
| Redact PDF | ✅ **DONE** | Phase 4 |
| OCR PDF | ✅ **DONE** | Phase 5 |
| PDF to PDF/A | ✅ **DONE** | Phase 5 |
| Repair PDF | ✅ **DONE** | Phase 5 |
| Compare PDF | ✅ **DONE** | Phase 5 |
| HTML to PDF | ✅ **DONE** | Phase 5 |
| Scan to PDF | ❌ Skipped (mobile only) | N/A |

**Progress: 26/26 tools complete (100%)** ✅

> **Note:** Phase 6 (Custom Workflows) was removed from scope - unnecessary complexity with minimal revenue impact. See BUSINESS.md for rationale.

---

## Current Implementation Status

### Backend (API + Worker) - 100% COMPLETE ✅

| Component | Status | Notes |
|-----------|--------|-------|
| Database Layer | ✅ | PostgreSQL with pgxpool |
| Cache Layer | ✅ | Redis client + token blacklist |
| Queue Layer | ✅ | Asynq job queue |
| Storage Service | ✅ | Local filesystem (S3-ready) |
| PDF Service | ✅ | pdfcpu + Ghostscript + Poppler |
| Auth Service | ✅ | JWT + bcrypt + httpOnly cookies |
| Usage Service | ✅ | Daily/monthly tracking (atomic) |
| Payment Service | ✅ | ASAAS integration (PIX, Card, Boleto) |
| File Handler | ✅ | Upload, download, delete, page_count |
| Job Handler | ✅ | Status, list, cancel (spec-compliant response format) |
| Auth Handler | ✅ | Register, login, logout, refresh |
| Tool Handlers | ✅ | All 25 tools (MVP + Phase 2-5) - **100% COMPLETE** |
| User Handler | ✅ | Profile, password, usage stats |
| Payment Handler | ✅ | Checkout, subscription, webhook |
| Task Handlers | ✅ | All 25 worker tasks implemented |
| Spec Compliance | ✅ | Job response format, result object, pageCount |
| CI/CD | ✅ | GitHub Actions workflow |
| Docker | ✅ | Multi-stage builds ready |
| **Security Hardening** | ✅ | See "Security Audit" section below |
| **Observability Stack** | ✅ | Prometheus, Grafana, Jaeger, Loki |
| **Metrics Endpoint** | ✅ | `/metrics` for Prometheus scraping |

### Frontend (Next.js) - SCAFFOLDING COMPLETE ✅

#### Foundation Layer

| Component | Status | File |
|-----------|--------|------|
| Project Structure | ✅ | Nx monorepo configured |
| Landing Page | ✅ | `src/app/(marketing)/page.tsx` |
| API Client (MVP) | ✅ | `src/lib/api.ts` (6 tools) |
| API Client (Full) | ✅ | `src/lib/api.ts` (25 tools + auth + payments) |
| Zustand Stores | ✅ | `src/store/index.ts` |
| TypeScript Types | ✅ | `src/types/index.ts` |

#### Custom Hooks

| Hook | Status | Purpose |
|------|--------|---------|
| useAuth | ✅ | Authentication state & actions |
| useFileUpload | ✅ | File upload with progress |
| useJobPolling | ✅ | Poll job status until complete |

#### Reusable Tool Components

| Component | Status | Purpose |
|-----------|--------|---------|
| ToolPageLayout | ✅ | Consistent wrapper for all tools |
| FileUploader | ✅ | Dropzone with react-dropzone |
| FileList | ✅ | Display files with drag-to-reorder |
| ProcessButton | ✅ | Submit operation button |
| ProgressIndicator | ✅ | Job progress bar |
| DownloadCard | ✅ | Download result card |

#### Auth & Dashboard Pages

| Page | Status | Route |
|------|--------|-------|
| Login | ✅ | `/login` |
| Register | ✅ | `/register` |
| Account | ✅ | `/account` |
| Subscription | ✅ | `/subscription` |

#### Tool Pages (25 total)

| # | Tool | Slug | Backend | Frontend |
|---|------|------|---------|----------|
| 1 | Merge PDF | /merge-pdf | ✅ | ✅ |
| 2 | Split PDF | /split-pdf | ✅ | ✅ |
| 3 | Compress PDF | /compress-pdf | ✅ | ✅ |
| 4 | Rotate PDF | /rotate-pdf | ✅ | ✅ |
| 5 | PDF to JPG | /pdf-to-jpg | ✅ | ✅ |
| 6 | JPG to PDF | /jpg-to-pdf | ✅ | ✅ |
| 7 | Word to PDF | /word-to-pdf | ✅ | ✅ |
| 8 | Excel to PDF | /excel-to-pdf | ✅ | ✅ |
| 9 | PPT to PDF | /ppt-to-pdf | ✅ | ✅ |
| 10 | PDF to Word | /pdf-to-word | ✅ | ✅ |
| 11 | PDF to Excel | /pdf-to-excel | ✅ | ✅ |
| 12 | PDF to PPT | /pdf-to-ppt | ✅ | ✅ |
| 13 | Watermark | /watermark | ✅ | ✅ |
| 14 | Page Numbers | /page-numbers | ✅ | ✅ |
| 15 | Organize PDF | /organize-pdf | ✅ | ✅ |
| 16 | Crop PDF | /crop-pdf | ✅ | ✅ |
| 17 | Protect PDF | /protect-pdf | ✅ | ✅ |
| 18 | Unlock PDF | /unlock-pdf | ✅ | ✅ |
| 19 | Sign PDF | /sign-pdf | ✅ | ✅ |
| 20 | Redact PDF | /redact-pdf | ✅ | ✅ |
| 21 | OCR PDF | /ocr-pdf | ✅ | ✅ |
| 22 | PDF to PDF/A | /pdf-to-pdfa | ✅ | ✅ |
| 23 | Repair PDF | /repair-pdf | ✅ | ✅ |
| 24 | Compare PDF | /compare-pdf | ✅ | ✅ |
| 25 | HTML to PDF | /html-to-pdf | ✅ | ✅ |

**Frontend Progress: 25/25 tool pages scaffolded ✅**

---

## Phase 1: MVP (P0) - Launch

| # | Tool | URL Slug | Library | Backend | Frontend |
|---|------|----------|---------|---------|----------|
| 1 | Merge PDF | /merge-pdf | pdfcpu | ✅ | ✅ |
| 2 | Split PDF | /split-pdf | pdfcpu | ✅ | ✅ |
| 3 | Compress PDF | /compress-pdf | Ghostscript | ✅ | ✅ |
| 4 | PDF to JPG | /pdf-to-jpg | Poppler | ✅ | ✅ |
| 5 | JPG to PDF | /jpg-to-pdf | pdfcpu | ✅ | ✅ |
| 6 | Rotate PDF | /rotate-pdf | pdfcpu | ✅ | ✅ |

**Legend:** ✅ Complete | ⏳ Pending | 🔄 In Progress

---

## API Endpoints (Ready)

### Authentication
```
POST /api/v1/auth/register    - User registration
POST /api/v1/auth/login       - User login (returns JWT)
POST /api/v1/auth/logout      - Clear refresh token
POST /api/v1/auth/refresh     - Refresh access token
```

### Files
```
POST   /api/v1/files/upload   - Upload file (PDF/image)
GET    /api/v1/files/:id      - Get file metadata
DELETE /api/v1/files/:id      - Delete file
GET    /api/v1/downloads/:id  - Download file
```

### Tools - Phase 1 (MVP)
```
POST /api/v1/tools/merge          - Merge multiple PDFs
POST /api/v1/tools/split          - Split PDF
POST /api/v1/tools/compress       - Compress PDF
POST /api/v1/tools/rotate         - Rotate PDF
POST /api/v1/tools/pdf-to-image   - Convert to images
POST /api/v1/tools/image-to-pdf   - Convert images to PDF
```

### Tools - Phase 2 (Office Conversion)
```
POST /api/v1/tools/word-to-pdf        - Word to PDF
POST /api/v1/tools/excel-to-pdf       - Excel to PDF
POST /api/v1/tools/powerpoint-to-pdf  - PowerPoint to PDF
POST /api/v1/tools/pdf-to-word        - PDF to Word
POST /api/v1/tools/pdf-to-excel       - PDF to Excel
POST /api/v1/tools/pdf-to-powerpoint  - PDF to PowerPoint
```

### Tools - Phase 3 (Editing & Organization)
```
POST /api/v1/tools/watermark      - Add text/image watermark
POST /api/v1/tools/page-numbers   - Add page numbers
POST /api/v1/tools/organize       - Reorder/delete pages
POST /api/v1/tools/crop           - Crop PDF pages
```

### Tools - Phase 4 (Security)
```
POST /api/v1/tools/protect        - Add password protection
POST /api/v1/tools/unlock         - Remove password protection
POST /api/v1/tools/sign           - Add electronic signature
POST /api/v1/tools/redact         - Black out content areas
```

### Tools - Phase 5 (Advanced)
```
POST /api/v1/tools/ocr            - OCR text recognition (Tesseract)
POST /api/v1/tools/pdfa           - Convert to PDF/A format
POST /api/v1/tools/repair         - Repair corrupted PDF
POST /api/v1/tools/compare        - Compare two PDFs
POST /api/v1/tools/html-to-pdf    - Convert URL/HTML to PDF
```

### Jobs
```
GET    /api/v1/jobs/:id       - Get job status + progress
DELETE /api/v1/jobs/:id       - Cancel job
GET    /api/v1/jobs/          - List user jobs (auth required)
```

### Users
```
GET   /api/v1/users/me           - Get current user profile
PATCH /api/v1/users/me/password  - Update password
GET   /api/v1/users/me/usage     - Get usage statistics
```

### Payments (ASAAS)
```
POST   /api/v1/payments/checkout      - Create subscription checkout
GET    /api/v1/payments/subscription  - Get subscription status
DELETE /api/v1/payments/subscription  - Cancel subscription
POST   /api/v1/payments/webhook       - ASAAS webhook handler
```

### Monitoring
```
GET /health         - Simple health check
GET /metrics        - Prometheus metrics endpoint
```

---

## Security Audit - COMPLETE ✅

### Vulnerabilities Fixed

| Vulnerability | Severity | Fix Applied | File |
|--------------|----------|-------------|------|
| IDOR - File Access | Critical | Ownership verification in all file operations | `handler/file.go` |
| IDOR - Job Access | Critical | User ownership check before status/cancel | `handler/job.go` |
| JWT Token Reuse After Logout | High | Redis-based token blacklist with JTI claims | `middleware/auth.go`, `cache/redis.go` |
| Refresh Token Theft | High | One-time use rotation (token invalidated after use) | `middleware/auth.go` |
| Race Condition - Quota Bypass | High | Atomic Redis INCR operations (TOCTOU prevention) | `service/usage/usage.go` |
| IP Spoofing in Rate Limiter | Medium | Sanitized IP extraction, ignore X-Forwarded-For | `middleware/ratelimit.go` |
| PATH Injection | Medium | Hardcoded executable paths, removed exec.LookPath | `service/pdf/pdf.go` |
| Missing JWT Issuer Validation | Medium | Added issuer check in OptionalAuthMiddleware | `middleware/auth.go` |
| Input Validation | Low | Request sanitizer middleware | `middleware/sanitizer.go` |
| Security Headers | Low | CSP, X-Frame-Options, etc. | `middleware/security.go` |

### Security Features Implemented

| Feature | Description | File |
|---------|-------------|------|
| Token Blacklisting | Revoked tokens stored in Redis with TTL | `cache/redis.go` |
| Refresh Token Rotation | Each refresh token is single-use | `middleware/auth.go` |
| Atomic Quota Enforcement | Redis INCR prevents race conditions | `cache/redis.go` |
| File Ownership Verification | All file ops check user ownership | `handler/file.go` |
| Request Sanitization | HTML/SQL injection prevention | `middleware/sanitizer.go` |
| Account Lockout | Failed login tracking | `handler/auth.go` |
| Body Size Limits | Different limits per endpoint type | `middleware/bodylimit.go` |

### Security Scan Results
```
✅ gosec:       0 issues (45 files, 8606 lines)
✅ govulncheck: 0 vulnerabilities in code
✅ Build:       Compiles successfully
```

### Critical Bug Fixes

| Bug | Cause | Fix | File |
|-----|-------|-----|------|
| Metrics Duplicate Label | Fiber reuses context buffers; `c.Path()` after `c.Next()` returned corrupted paths like `/metricsusers/me` | Capture path BEFORE `c.Next()` using `string(c.Request().URI().Path())` | `middleware/metrics.go` |
| Token Blacklist Metric Not Recording | `RecordTokenBlacklist()` wasn't called | Added call in `BlacklistAccessToken()` | `middleware/auth.go` |
| Logout Not Blacklisting Token | Logout route missing AuthMiddleware | Added AuthMiddleware to logout route group | `server/server.go` |

---

## Observability Stack - COMPLETE ✅

### Three Pillars of Observability

| Pillar | Tool | Port | Purpose |
|--------|------|------|---------|
| **Metrics** | Prometheus | 9090 | Time-series metrics collection |
| **Logs** | Loki + Promtail | 3100 | Centralized log aggregation |
| **Traces** | Jaeger | 16686 | Distributed tracing |

### Full Stack Components

| Service | Port | Profile | Purpose |
|---------|------|---------|---------|
| PostgreSQL | 5432 | default | Primary database |
| Redis | 6379 | default | Cache + job queue |
| MailHog | 8025 | dev | Email testing |
| OTel Collector | 4317/4318 | dev | Vendor-neutral telemetry router |
| Jaeger | 16686 | dev | Trace visualization |
| Loki | 3100 | dev | Log storage (S3-compatible) |
| Promtail | - | dev | Log shipping agent |
| Prometheus | 9090 | dev | Metrics scraping + alerting |
| Alertmanager | 9093 | dev | Alert routing |
| Grafana | 3001 | dev | Dashboards + visualization |

### Docker Compose Profiles

```bash
# Production (core only)
docker-compose up -d

# Development (full observability)
docker-compose --profile dev up -d
```

### Prometheus Metrics Exposed

| Metric | Type | Labels | Description |
|--------|------|--------|-------------|
| `http_requests_total` | Counter | method, path, status | Total HTTP requests |
| `http_request_duration_seconds` | Histogram | method, path, status | Request latency |
| `http_requests_in_flight` | Gauge | - | Active requests |
| `auth_attempts_total` | Counter | result, method | Login attempts |
| `account_lockouts_total` | Counter | - | Account lockouts |
| `token_blacklist_total` | Counter | - | Tokens blacklisted |
| `auth_revoked_token_attempts_total` | Counter | - | Revoked token usage |
| `rate_limit_hits_total` | Counter | endpoint | Rate limit triggers |
| `file_upload_total` | Counter | status, mime_type | File uploads |
| `file_upload_rejected_total` | Counter | reason | Rejected uploads |
| `file_upload_bytes` | Histogram | - | Upload sizes |
| `jobs_total` | Counter | job_type, status | Jobs processed |
| `job_processing_duration_seconds` | Histogram | job_type, status | Job processing time |
| `payment_events_total` | Counter | event, status | Payment events |
| `subscription_events_total` | Counter | event | Subscription changes |
| `quota_exceeded_total` | Counter | tier, limit_type | Quota violations |
| `db_query_duration_seconds` | Histogram | operation | Database latency |
| `external_service_requests_total` | Counter | service | External API calls |

### Security Alerts (Prometheus)

| Alert | Condition | Severity |
|-------|-----------|----------|
| `HighAuthFailureRate` | >10 failed logins/5min | warning |
| `BruteForceDetected` | >50 failed logins/5min | critical |
| `AccountLockoutsSpike` | >5 lockouts/hour | warning |
| `RateLimitAbuse` | >100 hits/5min | warning |
| `MassRateLimitHits` | >500 hits/5min | critical |
| `SuspiciousTokenActivity` | >10 revoked token attempts/hour | critical |
| `FileUploadAbuseDetected` | >50 rejected uploads/hour | warning |
| `MaliciousUploadPattern` | >100 rejected uploads/hour | critical |
| `HighServerErrorRate` | >5% 5xx errors | warning |
| `CriticalServerErrorRate` | >10% 5xx errors | critical |

### Grafana Dashboards

| Dashboard | UID | Panels |
|-----------|-----|--------|
| API Overview | `pdfbrasil-api` | Request Rate, P95 Latency, 5xx Errors, Active Requests, Requests by Path, P95 Latency by Path, Status Codes, Auth Events, Jobs, Uploads |
| Security Overview | `pdfbrasil-security` | Failed auth, lockouts, rate limits, token abuse, HTTP status |

### Infrastructure Files

```
infra/
├── prometheus/
│   ├── prometheus.yml        # Scrape config
│   └── alerts.yml            # Alert rules
├── alertmanager/
│   └── alertmanager.yml      # Alert routing
├── grafana/
│   ├── provisioning/
│   │   ├── datasources/
│   │   │   └── datasources.yml
│   │   └── dashboards/
│   │       └── dashboards.yml
│   └── dashboards/
│       ├── pdfbrasil-main.json       # API Overview dashboard
│       └── security-overview.json     # Security alerts dashboard
├── loki/
│   └── loki-config.yaml      # Log storage config
├── promtail/
│   └── promtail-config.yaml  # Log shipping config
└── otel/
    └── otel-collector-config.yaml  # OTel routing
```

---

## Phase 2: Office Conversion (P1) - COMPLETE ✅
**Goal:** Attract office users

| # | Tool | URL Slug | Library | Status |
|---|------|----------|---------|--------|
| 7 | Word to PDF | /word-to-pdf | LibreOffice | ✅ |
| 8 | Excel to PDF | /excel-to-pdf | LibreOffice | ✅ |
| 9 | PowerPoint to PDF | /ppt-to-pdf | LibreOffice | ✅ |
| 10 | PDF to Word | /pdf-to-word | LibreOffice | ✅ |
| 11 | PDF to Excel | /pdf-to-excel | Poppler + Python | ✅ |
| 12 | PDF to PowerPoint | /pdf-to-ppt | Poppler + Python | ✅ |

**Implementation Notes:**
- Office → PDF: Uses LibreOffice headless conversion
- PDF → Word: Uses LibreOffice with `writer_pdf_import` filter
- PDF → Excel/PowerPoint: Converts PDF pages to images, embeds in XLSX/PPTX (python-pptx, openpyxl)

---

## Phase 3: Editing & Organization (P1) - COMPLETE ✅
**Goal:** Complete tool set (iLovePDF parity)

| # | Tool | URL Slug | Library | Notes | Status |
|---|------|----------|---------|-------|--------|
| 13 | Watermark | /watermark | pdfcpu | Text/image overlay | ✅ |
| 14 | Page Numbers | /page-numbers | pdfcpu | Add pagination | ✅ |
| 15 | Organize PDF | /organize-pdf | pdfcpu | Reorder/delete pages | ✅ |
| 16 | Crop PDF | /crop-pdf | pdfcpu | Trim margins, select areas | ✅ |

**Implementation Notes:**
- Watermark: Supports text and image watermarks with position, opacity, scale, rotation
- Page Numbers: Multiple formats (1, 1/n, Page 1, Page 1 of n), customizable position/font
- Organize: Reorder pages with custom order or delete specific pages
- Crop: Margins mode (trim edges) or box mode (define crop area)

---

## Phase 4: Security (P2) - COMPLETE ✅
**Goal:** Enterprise features

| # | Tool | URL Slug | Library | Notes | Status |
|---|------|----------|---------|-------|--------|
| 17 | Protect PDF | /protect-pdf | pdfcpu | Add password | ✅ |
| 18 | Unlock PDF | /unlock-pdf | pdfcpu | Remove password | ✅ |
| 19 | Sign PDF | /sign-pdf | pdfcpu | Electronic signature | ✅ |
| 20 | Redact PDF | /redact-pdf | pdfcpu | Black out content | ✅ |

**Implementation Notes:**
- Protect: AES-256 encryption with user/owner passwords and permission controls
- Unlock: Decrypts PDF with correct password
- Sign: Text or image signature placement on any page
- Redact: Black rectangle overlay on specified areas (coordinates-based)

---

## Phase 5: Advanced (P2) - COMPLETE ✅
**Goal:** Premium differentiators (iLovePDF parity)

| # | Tool | URL Slug | Library | Notes | Status |
|---|------|----------|---------|-------|--------|
| 21 | OCR PDF | /ocr-pdf | ocrmypdf | Premium only - text recognition | ✅ |
| 22 | PDF/A Conversion | /pdf-to-pdfa | Ghostscript | ISO archival format | ✅ |
| 23 | Repair PDF | /repair-pdf | pdfcpu | Fix corrupted files | ✅ |
| 24 | Compare PDF | /compare-pdf | pdfcpu | Side-by-side merge | ✅ |
| 25 | HTML to PDF | /html-to-pdf | wkhtmltopdf | Web page/HTML capture | ✅ |

**Implementation Notes:**
- OCR: Uses ocrmypdf with Tesseract, supports multiple languages (default: Portuguese)
- PDF/A: Ghostscript conversion to PDF/A-1b, 2b, or 3b standards
- Repair: pdfcpu optimize with relaxed validation
- Compare: Merges two PDFs for side-by-side comparison
- HTML to PDF: wkhtmltopdf with page size, margins, orientation, scale options

---

## Premium-Only Features

These tools are **only available for Premium users**:

| Tool | Reason |
|------|--------|
| OCR PDF | High server cost (Tesseract is CPU-intensive) |
| PDF/A | Niche professional use |
| Sign PDF | Legal liability, e-signature compliance |
| Compare PDF | Complex processing, enterprise use |
| Redact PDF | Sensitive operations, compliance |

---

## URL Structure

### Pattern
```
https://pdfbrasil.com.br/{tool-slug}

Examples:
https://pdfbrasil.com.br/merge-pdf
https://pdfbrasil.com.br/compress-pdf
https://pdfbrasil.com.br/pdf-to-jpg
```

### SEO Considerations
- All URLs in English (developer-friendly, internationalization-ready)
- Hyphens between words
- No special characters or accents in URLs
- UI text remains in Portuguese for Brazilian users

---

## Libraries by Tool

### pdfcpu (Go native)
- Merge PDF ✅
- Split PDF ✅
- Rotate PDF ✅
- Organize PDF ✅
- JPG to PDF ✅
- Watermark ✅
- Page Numbers ✅
- Crop PDF ✅
- Protect PDF ✅
- Unlock PDF ✅
- Sign PDF ✅
- Redact PDF ✅

### Ghostscript (CLI)
- Compress PDF ✅
- PDF/A Conversion

### LibreOffice (CLI)
- Word to PDF
- Excel to PDF
- PowerPoint to PDF
- PDF to Word
- PDF to Excel
- PDF to PowerPoint

### Poppler (CLI)
- PDF to JPG/PNG ✅

### Tesseract (CLI)
- OCR PDF

### Custom Implementation
- Sign PDF (canvas + PDF embedding)
- Compare PDF (diff algorithm)
- Repair PDF (structure validation)
- Edit PDF (annotation layer)
- Redact PDF (rectangle overlay)

---

## NOT Building (Ever)

| Feature | Reason |
|---------|--------|
| Mobile App (iOS) | 30% Apple fee |
| Mobile App (Android) | 30% Google fee |
| Desktop App | Maintenance burden |
| Public API | Different business model |
| Enterprise SSO | Different market |
| White-label | Different market |
| Document Storage | Liability, storage costs |
| Cloud Integrations | Complexity, auth issues |
| Custom Workflows | Low ROI, scope creep (removed from Phase 6) |
| Scan to PDF | Mobile-only feature |

---

## Implementation Priority Matrix

```
                    HIGH IMPACT
                         │
    ┌────────────────────┼────────────────────┐
    │                    │                    │
    │   P0 - MVP ✅      │   P1 - Growth      │
    │   Merge, Split,    │   Office Convert,  │
    │   Compress, Rotate │   Watermark, Edit  │
    │   JPG↔PDF         │                    │
    │   (Backend Done)   │                    │
LOW ├────────────────────┼────────────────────┤ HIGH
EFFORT                   │                    EFFORT
    │                    │                    │
    │   Nice-to-have     │   P2 - Premium     │
    │   Page Numbers,    │   OCR, Sign,       │
    │   HTML to PDF      │   Compare, Redact  │
    │                    │                    │
    └────────────────────┼────────────────────┘
                         │
                    LOW IMPACT
```

---

## Success Metrics per Tool

| Tool | Primary Metric | Target |
|------|----------------|--------|
| Merge PDF | Jobs/day | 1,000 |
| Compress PDF | MB processed/day | 10 GB |
| Split PDF | Jobs/day | 500 |
| PDF to JPG | Jobs/day | 500 |
| Word to PDF | Jobs/day | 300 |
| OCR PDF | Premium conversions | 10% |

---

## Git Commits History

```
5d7ab16 chore: initial nx monorepo scaffold
f2b6ce8 feat(api): complete backend infrastructure with handlers and middleware
200d099 feat(api): implement complete PDF processing pipeline
bc53490 docs: update TOOLS-ROADMAP with implementation status
ab22239 feat(api): complete all backend endpoints
[xxx]   feat(api): align job response format with spec (pageCount, result object, total size validation)
[xxx]   fix(api): IDOR vulnerabilities - file and job ownership verification
[xxx]   feat(api): JWT token blacklisting with Redis
[xxx]   feat(api): refresh token rotation (one-time use)
[xxx]   fix(api): race condition in quota enforcement (atomic Redis INCR)
[xxx]   fix(api): IP spoofing bypass in rate limiter
[xxx]   fix(api): PATH injection vulnerability in PDF service
[xxx]   feat(api): Prometheus metrics middleware and /metrics endpoint
[xxx]   feat(infra): complete observability stack (Prometheus, Grafana, Jaeger, Loki)
[xxx]   feat(infra): security alerts and Grafana dashboards
```

---

## Next Steps (Frontend - Natalia)

### Environment Setup
1. Start backend services:
   ```bash
   # Core services only
   docker-compose up -d

   # With full observability (recommended for dev)
   docker-compose --profile dev up -d
   ```
2. Start API: `nx serve api`

### Frontend Development
1. Run `cd apps/web && npx shadcn@latest init --defaults`
2. Add shadcn components: `npx shadcn@latest add button card input progress toast`
3. Implement FileUploader component with react-dropzone
4. Implement drag-and-drop reordering with @dnd-kit
5. Implement job progress polling with React Query
6. Style tool pages following FRONTEND-GUIDE.md
7. Connect to backend API endpoints

### Observability Access (Dev Mode)
| Service | URL | Purpose |
|---------|-----|---------|
| API | http://localhost:8080 | Backend API |
| API Metrics | http://localhost:8080/metrics | Prometheus metrics |
| Grafana | http://localhost:3001 | Dashboards (admin/admin) |
| Prometheus | http://localhost:9090 | Metrics queries |
| Jaeger | http://localhost:16686 | Trace visualization |
| MailHog | http://localhost:8025 | Email testing |

### Backend Security Notes
- All file operations verify ownership (authenticated users only)
- Tokens are blacklisted on logout
- Refresh tokens are single-use (rotation)
- Daily quota is enforced atomically
- Rate limiting uses sanitized IP (no X-Forwarded-For spoofing)

---

## Backend Tools Testing Checklist

Before Phase 5, all 20 tools must be re-tested to ensure 100% functionality.

### How to Test
```bash
# 1. Start services
docker-compose up -d  # PostgreSQL + Redis
cd apps/api && ./main &  # API server
cd apps/api && ./worker &  # Worker

# 2. Upload test file
curl -X POST http://localhost:8080/api/v1/files/upload \
  -F "file=@test.pdf;type=application/pdf"
# Save the file ID from response

# 3. Test each tool (replace FILE_ID with actual ID)
curl -X POST http://localhost:8080/api/v1/tools/{tool-name} \
  -H "Content-Type: application/json" \
  -d '{"fileId": "FILE_ID", ...options}'

# 4. Check job status
curl http://localhost:8080/api/v1/jobs/{JOB_ID}
```

### Phase 1: MVP Tools (6 tools)
| Tool | Endpoint | Test Status |
|------|----------|-------------|
| Merge PDF | POST /tools/merge | ⏳ |
| Split PDF | POST /tools/split | ⏳ |
| Compress PDF | POST /tools/compress | ⏳ |
| Rotate PDF | POST /tools/rotate | ⏳ |
| PDF to Image | POST /tools/pdf-to-image | ⏳ |
| Image to PDF | POST /tools/image-to-pdf | ⏳ |

### Phase 2: Office Conversions (6 tools)
| Tool | Endpoint | Test Status |
|------|----------|-------------|
| Word to PDF | POST /tools/word-to-pdf | ⏳ |
| Excel to PDF | POST /tools/excel-to-pdf | ⏳ |
| PowerPoint to PDF | POST /tools/powerpoint-to-pdf | ⏳ |
| PDF to Word | POST /tools/pdf-to-word | ⏳ |
| PDF to Excel | POST /tools/pdf-to-excel | ⏳ |
| PDF to PowerPoint | POST /tools/pdf-to-powerpoint | ⏳ |

### Phase 3: Editing & Organization (4 tools)
| Tool | Endpoint | Test Status |
|------|----------|-------------|
| Watermark | POST /tools/watermark | ⏳ |
| Page Numbers | POST /tools/page-numbers | ⏳ |
| Organize PDF | POST /tools/organize | ⏳ |
| Crop PDF | POST /tools/crop | ⏳ |

### Phase 4: Security (4 tools)
| Tool | Endpoint | Test Status |
|------|----------|-------------|
| Protect PDF | POST /tools/protect | ⏳ |
| Unlock PDF | POST /tools/unlock | ⏳ |
| Sign PDF | POST /tools/sign | ⏳ |
| Redact PDF | POST /tools/redact | ⏳ |

---

## Phase 6: Admin Dashboard & RBAC - IN PROGRESS 🔄

**Goal:** 360-degree business visibility - customers, revenue, usage, payments

### Overview

Build an admin portal for founders to manage the business without needing external tools like ChartMogul or MixPanel.

### RBAC (Role-Based Access Control)

| Role | Access Level | Description |
|------|--------------|-------------|
| `user` | Default | Standard customer access |
| `admin` | Full | All admin endpoints + user impersonation |

### Admin API Endpoints

```
# Users Management
GET    /api/v1/admin/users              - List all users (paginated, searchable)
GET    /api/v1/admin/users/:id          - Get user details
PATCH  /api/v1/admin/users/:id          - Update user (plan, status)
DELETE /api/v1/admin/users/:id          - Deactivate user
POST   /api/v1/admin/users/:id/impersonate - Login as user (audit logged)

# Analytics & Metrics
GET    /api/v1/admin/metrics/overview   - MRR, ARR, active users, churn
GET    /api/v1/admin/metrics/revenue    - Revenue breakdown (daily/monthly)
GET    /api/v1/admin/metrics/usage      - Tool usage stats
GET    /api/v1/admin/metrics/conversions - Free → Premium funnel

# Payments & Subscriptions
GET    /api/v1/admin/payments           - All payments (filterable)
GET    /api/v1/admin/payments/failed    - Failed/pending payments
GET    /api/v1/admin/subscriptions      - All subscriptions
PATCH  /api/v1/admin/subscriptions/:id  - Override subscription (extend, upgrade)

# System
GET    /api/v1/admin/jobs               - All jobs (system-wide)
GET    /api/v1/admin/audit-log          - Security audit trail
POST   /api/v1/admin/announcements      - Broadcast to all users (future)
```

### Admin Dashboard Pages

| Page | Route | Purpose |
|------|-------|---------|
| Overview | `/admin` | KPIs: MRR, users, conversions |
| Users | `/admin/users` | User list, search, edit |
| User Detail | `/admin/users/[id]` | Single user view + actions |
| Revenue | `/admin/revenue` | Revenue charts, breakdown |
| Payments | `/admin/payments` | Payment history, failed payments |
| Subscriptions | `/admin/subscriptions` | All subscriptions, override |
| Usage | `/admin/usage` | Tool usage analytics |
| Audit Log | `/admin/audit` | Security events |

### Implementation Checklist

#### Backend (Go)

| Task | Status | File |
|------|--------|------|
| Add `Role` field to User model | ⏳ | `internal/model/user.go` |
| Add role to DB migration | ⏳ | `migrations/` |
| Create AdminMiddleware | ⏳ | `internal/middleware/admin.go` |
| Admin users handler | ⏳ | `internal/handler/admin_users.go` |
| Admin metrics handler | ⏳ | `internal/handler/admin_metrics.go` |
| Admin payments handler | ⏳ | `internal/handler/admin_payments.go` |
| Admin service layer | ⏳ | `internal/service/admin/` |
| Register admin routes | ⏳ | `internal/server/server.go` |

#### Frontend (Next.js)

| Task | Status | File |
|------|--------|------|
| Admin layout | ⏳ | `app/(admin)/layout.tsx` |
| Admin sidebar | ⏳ | `components/admin/Sidebar.tsx` |
| Overview dashboard | ⏳ | `app/(admin)/admin/page.tsx` |
| Users list page | ⏳ | `app/(admin)/admin/users/page.tsx` |
| User detail page | ⏳ | `app/(admin)/admin/users/[id]/page.tsx` |
| Revenue page | ⏳ | `app/(admin)/admin/revenue/page.tsx` |
| Payments page | ⏳ | `app/(admin)/admin/payments/page.tsx` |
| Chart components | ⏳ | `components/admin/charts/` |
| Admin API client | ⏳ | `lib/api.ts` (admin section) |
| Admin auth guard | ⏳ | `hooks/useAdminAuth.ts` |

### Dashboard Metrics

#### Overview Page KPIs

| Metric | Calculation | Display |
|--------|-------------|---------|
| MRR | Sum of active monthly subscriptions | R$ with trend |
| ARR | MRR × 12 | R$ with trend |
| Active Users | Users with activity in last 30 days | Count + chart |
| Premium Users | Users with active premium subscription | Count + % |
| Conversion Rate | Premium / Total registered | Percentage |
| Churn Rate | Canceled last 30 days / Active start of period | Percentage |
| Daily Signups | New registrations today | Count + sparkline |
| Daily Revenue | Revenue collected today | R$ + sparkline |

#### Revenue Page Charts

| Chart | Type | Data |
|-------|------|------|
| Revenue Over Time | Line chart | Daily/Monthly revenue |
| Revenue by Payment Method | Pie chart | PIX vs Card vs Boleto |
| Revenue by Plan | Bar chart | Monthly vs Yearly |
| MRR Growth | Area chart | MRR trend over months |

#### Users Page Features

| Feature | Description |
|---------|-------------|
| Search | By email, name |
| Filter | By plan (free/premium), status (active/inactive) |
| Sort | By signup date, last activity, revenue |
| Bulk Actions | Export CSV |
| Quick Actions | Upgrade, extend, deactivate |

#### Payments Page Features

| Feature | Description |
|---------|-------------|
| Status Filter | Pending, Confirmed, Failed, Refunded |
| Date Range | Filter by payment date |
| Failed Payments Alert | Highlighted section for action |
| Retry Action | Trigger payment retry via ASAAS |
| Export | CSV download |

### Tech Stack for Admin

| Component | Library | Reason |
|-----------|---------|--------|
| Charts | Recharts | React-native, good docs, shadcn compatible |
| Tables | @tanstack/react-table | Sorting, filtering, pagination |
| Date Picker | react-day-picker | shadcn default |
| Export | json2csv | Simple CSV export |

### Security Considerations

| Concern | Solution |
|---------|----------|
| Admin Access | Role check middleware on all `/admin` routes |
| Impersonation | Audit log entry + time-limited session |
| Sensitive Data | Mask payment details (last 4 digits only) |
| Rate Limiting | Separate rate limits for admin endpoints |
| IP Restriction | Optional: whitelist admin IPs (future) |

### Database Changes

```sql
-- Add role column to users table
ALTER TABLE users ADD COLUMN role VARCHAR(20) DEFAULT 'user' NOT NULL;
CREATE INDEX idx_users_role ON users(role);

-- Create admin_audit_log table
CREATE TABLE admin_audit_log (
  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  admin_id UUID NOT NULL REFERENCES users(id),
  action VARCHAR(100) NOT NULL,
  target_type VARCHAR(50),
  target_id UUID,
  details JSONB,
  ip_address VARCHAR(45),
  created_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_admin_audit_admin_id ON admin_audit_log(admin_id);
CREATE INDEX idx_admin_audit_created_at ON admin_audit_log(created_at);
```

### Priority Order

1. **Phase 6.1** - Foundation
   - User role model + migration
   - Admin middleware
   - Basic admin routes protection

2. **Phase 6.2** - Users Management
   - List users endpoint + page
   - User detail endpoint + page
   - Edit user functionality

3. **Phase 6.3** - Revenue & Metrics
   - Metrics aggregation queries
   - Overview dashboard
   - Revenue charts

4. **Phase 6.4** - Payments
   - Payment list with filters
   - Failed payments view
   - Subscription management

5. **Phase 6.5** - Polish
   - Audit logging
   - Export functionality
   - Impersonation (optional)

---

*This roadmap is subject to change based on user feedback and market conditions.

**Last Updated:** December 27, 2024
**Security Status:** Hardened (gosec: 0 issues, govulncheck: 0 vulnerabilities)
**Observability Status:** Full stack operational (Prometheus, Grafana, Jaeger, Loki)
**Backend Progress:** ✅ **COMPLETE** - Phase 1-5 done (25/25 tools = 100%)
**Frontend Scaffolding:** ✅ **COMPLETE** - All 25 tool pages, auth & dashboard pages scaffolded
**Admin Dashboard:** 🔄 **IN PROGRESS** - Phase 6 started*
