# PDF Brasil - Development Setup Guide

This guide will help you set up the PDF Brasil development environment.

## Prerequisites

Before starting, ensure you have the following installed:

- **Node.js** 20+ (LTS recommended)
- **Go** 1.22+
- **Docker** & Docker Compose
- **Make** (usually pre-installed on Linux/macOS)
- **Git**

### Recommended Tools

- **VS Code** with extensions:
  - Go
  - ESLint
  - Prettier
  - Tailwind CSS IntelliSense
- **golangci-lint** for Go linting

## Quick Start

```bash
# 1. Clone the repository
git clone <repo-url>
cd nx-pdfbrasil-app

# 2. Copy environment file
cp .env.example .env

# 3. Install dependencies
make install

# 4. Start Docker services (PostgreSQL, Redis)
make docker-up

# 5. Start development servers
make dev
```

This will start:
- **Go API** on http://localhost:8080
- **Next.js** on http://localhost:3000

## Detailed Setup

### 1. Environment Configuration

Copy the example environment file:

```bash
cp .env.example .env
```

The default values work for local development. Key variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `API_PORT` | 8080 | Go API port |
| `DB_HOST` | localhost | PostgreSQL host |
| `REDIS_HOST` | localhost | Redis host |

### 2. Install Dependencies

```bash
# Install all dependencies (Node.js + Go)
make install

# Or manually:
npm install
cd apps/api && go mod download
```

### 3. Docker Services

Start PostgreSQL and Redis:

```bash
make docker-up
```

Check if services are running:

```bash
docker-compose ps
```

Expected output:
```
NAME                 STATUS    PORTS
pdfbrasil-postgres   running   0.0.0.0:5432->5432/tcp
pdfbrasil-redis      running   0.0.0.0:6379->6379/tcp
```

### 4. Database Setup

Run migrations:

```bash
make migrate
```

Connect to database (optional):

```bash
make db-shell
```

### 5. Start Development

Start all services:

```bash
make dev
```

Or start individually:

```bash
# Terminal 1: Go API
make dev-api

# Terminal 2: Next.js
make dev-web

# Terminal 3: Asynq Worker (optional)
make dev-worker
```

## Development Workflow

### Running Tests

```bash
# Run all tests
make test

# Run Go tests only
cd apps/api && go test ./...

# Run Next.js tests
cd apps/web && npm test
```

### Linting

```bash
# Run all linters
make lint

# Go linting
cd apps/api && golangci-lint run

# Next.js linting
cd apps/web && npm run lint
```

### Building

```bash
# Build all
make build

# Build Go API
make build-api

# Build Next.js
make build-web
```

## Project Structure

```
nx-pdfbrasil-app/
├── apps/
│   ├── api/         # Go backend
│   └── web/         # Next.js frontend
├── docs/            # Documentation
├── infra/           # Docker configs
├── specs/           # Feature specifications
├── docker-compose.yml
├── Makefile
└── package.json
```

## Useful Commands

| Command | Description |
|---------|-------------|
| `make help` | Show all available commands |
| `make dev` | Start all development servers |
| `make docker-up` | Start Docker services |
| `make docker-down` | Stop Docker services |
| `make docker-logs` | View Docker logs |
| `make db-shell` | Open PostgreSQL shell |
| `make redis-shell` | Open Redis CLI |
| `make clean` | Clean build artifacts |

## Troubleshooting

### Port Already in Use

```bash
# Find process using port
lsof -i :8080  # or :3000

# Kill process
kill -9 <PID>
```

### Docker Issues

```bash
# Reset Docker
make docker-down
docker system prune
make docker-up
```

### Go Module Issues

```bash
cd apps/api
go mod tidy
go mod download
```

### Node.js Issues

```bash
rm -rf node_modules
rm package-lock.json
npm install
```

## Setting Up shadcn/ui

After the initial setup, add shadcn/ui components:

```bash
cd apps/web
npx shadcn@latest init --defaults
npx shadcn@latest add button card input progress toast
```

## IDE Configuration

### VS Code Settings

Add to `.vscode/settings.json`:

```json
{
  "editor.formatOnSave": true,
  "editor.defaultFormatter": "esbenp.prettier-vscode",
  "[go]": {
    "editor.defaultFormatter": "golang.go"
  },
  "go.lintTool": "golangci-lint",
  "go.lintFlags": ["--fast"],
  "tailwindCSS.includeLanguages": {
    "typescript": "javascript",
    "typescriptreact": "javascript"
  }
}
```

## Need Help?

- Check `CLAUDE.md` for project governance rules
- Check `docs/FRONTEND-GUIDE.md` for frontend patterns
- Check `docs/TOOLS-ROADMAP.md` for feature roadmap

If you're stuck, ask Josué!
