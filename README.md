# PDF Brasil

> Ferramentas PDF grátis online para o mercado brasileiro.

**Free online PDF tools for the Brazilian market.**

## Overview

PDF Brasil is a SaaS B2C platform offering free and premium PDF tools, similar to iLovePDF but tailored for Brazilian users with native PIX payment integration.

### MVP Tools (Phase 1)

| Tool | PT-BR Name | URL |
|------|------------|-----|
| Merge PDF | Juntar PDF | /juntar-pdf |
| Split PDF | Dividir PDF | /dividir-pdf |
| Compress PDF | Comprimir PDF | /comprimir-pdf |
| PDF to JPG | PDF para JPG | /pdf-para-jpg |
| JPG to PDF | JPG para PDF | /jpg-para-pdf |
| Rotate PDF | Rotacionar PDF | /rotacionar-pdf |

## Tech Stack

### Backend
- **Go 1.22+** with Fiber framework
- **Asynq** for job queue (Redis-based)
- **PostgreSQL 16** for data storage
- **pdfcpu**, Ghostscript, Poppler for PDF processing

### Frontend
- **Next.js 14** with App Router
- **TypeScript** (strict mode)
- **Tailwind CSS** + **shadcn/ui**
- **Zustand** for state management
- **React Query** for data fetching

### Infrastructure
- **Nx** monorepo
- **Docker** + Docker Compose
- **Hetzner VPS** for hosting
- **Cloudflare** for CDN/DNS

## Quick Start

### Prerequisites

- Node.js 20+
- Go 1.22+
- Docker & Docker Compose
- Make

### Installation

```bash
# Clone the repository
git clone <repo-url>
cd nx-pdfbrasil-app

# Install dependencies
make install

# Copy environment file
cp .env.example .env

# Start Docker services (PostgreSQL, Redis)
make docker-up

# Run database migrations
make migrate

# Start development servers
make dev
```

### Available Commands

```bash
make help          # Show all commands
make dev           # Start all services
make dev-api       # Start only Go API
make dev-web       # Start only Next.js
make build         # Build all projects
make lint          # Run linters
make test          # Run tests
make docker-up     # Start Docker services
make docker-down   # Stop Docker services
```

## Project Structure

```
nx-pdfbrasil-app/
├── apps/
│   ├── api/          # Go backend (Fiber + Asynq)
│   └── web/          # Next.js frontend
├── libs/             # Shared libraries
├── infra/            # Docker configs
├── specs/            # Feature specifications
├── docs/             # Documentation
├── CLAUDE.md         # Project governance (AI rules)
└── Makefile          # Developer commands
```

## Documentation

- [CLAUDE.md](./CLAUDE.md) - Project governance and AI rules
- [docs/FRONTEND-GUIDE.md](./docs/FRONTEND-GUIDE.md) - Frontend development guide
- [docs/TOOLS-ROADMAP.md](./docs/TOOLS-ROADMAP.md) - Full product roadmap

## Team

- **Josué** - Tech Lead / Backend Engineer
- **Natalia** - Frontend Engineer (AI-assisted)

## License

Proprietary - All rights reserved.
# NPX-PDF-BRASIL
