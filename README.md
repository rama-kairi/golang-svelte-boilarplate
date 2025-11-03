# NexMemory

A full-stack application with Go backend and SvelteKit frontend, embedded into a single binary for easy deployment.

## Project Structure

```
nexmemory/
├── cmd/
│   └── server/
│       └── main.go              # Main Go application entry point
├── internal/
│   ├── api/
│   │   └── handlers.go          # API route handlers
│   └── frontend/
│       └── embed.go             # Frontend embedding logic
├── frontend/                    # SvelteKit application
│   ├── src/
│   ├── static/
│   ├── svelte.config.js         # SvelteKit config with adapter-static
│   ├── package.json
│   └── vite.config.js
├── go.mod
└── README.md
```

## Prerequisites

- Go 1.25.0 or later
- Bun 1.3.0 or later (package manager)
- golangci-lint (optional, for enhanced Go linting)

## Setup

### 1. Install Bun

If you don't have Bun installed:

```bash
curl -fsSL https://bun.sh/install | bash
```

### 2. Install Frontend Dependencies

```bash
cd frontend
bun install
cd ..
```

### 3. Install Root Dependencies (Lefthook)

```bash
bun install
```

### 4. Install Git Hooks

```bash
bun run setup:hooks
```

This installs Lefthook git hooks for automated linting and formatting.

### 5. Build Frontend

```bash
cd frontend
bun run build
cd ..
```

The frontend will be built to `frontend/build/` directory.

### 6. Build Go Binary

```bash
go generate ./...
go build -o nexmemory ./cmd/server
```

The `go generate` command will automatically:
- Install frontend dependencies (`bun install`)
- Build the frontend (`bun run build`)

This ensures the frontend build is embedded into the Go binary.

## Running the Application

### Development Mode

**Option 1: Run Go server with embedded frontend**
```bash
go generate ./...
go run ./cmd/server
```

**Option 2: Run frontend dev server separately**
```bash
# Terminal 1: Run Go server (API only)
go run ./cmd/server

# Terminal 2: Run SvelteKit dev server
cd frontend
bun run dev
```

For Option 2, configure your frontend to proxy API requests to `http://localhost:3000/api`.

### Production Mode

Build and run the single binary:

```bash
go generate ./...
go build -o nexmemory ./cmd/server
./nexmemory
```

The server will start on port 3000 by default (configurable via `PORT` environment variable).

## API Endpoints

- `GET /api/version` - Returns API version and status

## Frontend

The SvelteKit frontend is embedded into the Go binary and served at the root path (`/`). All routes except `/api/*` are handled by the frontend, which supports client-side routing.

## Build Process

1. **Frontend Build**: SvelteKit builds static assets to `frontend/build/`
2. **Go Embed**: Go's `embed` package includes the build directory in the binary
3. **Single Binary**: The final binary contains both backend and frontend

## Development Workflow

1. Make changes to frontend code in `frontend/src/`
2. Run `go generate ./...` to rebuild frontend and update embedding
3. Run `go run ./cmd/server` to test changes
4. For faster frontend iteration, use `bun run dev` in the frontend directory

## Code Quality Tools

### Frontend (Biome)

- **Format**: `cd frontend && bun run format`
- **Lint**: `cd frontend && bun run lint`
- **Check formatting**: `cd frontend && bun run format:check`
- **Check linting**: `cd frontend && bun run lint:check`
- **Check everything**: `cd frontend && bun run check-all`

### Backend (Go)

- **Format**: `make format` or `gofmt -w .`
- **Lint**: `make lint` or `golangci-lint run ./...`
- **Vet**: `make vet` or `go vet ./...`
- **Tidy**: `make tidy` or `go mod tidy`
- **All checks**: `make check`

### Git Hooks (Lefthook)

Lefthook automatically runs:
- **Pre-commit**: Formats and lints frontend and backend code
- **Pre-push**: Runs comprehensive checks before pushing

To manually run hooks:
```bash
lefthook run pre-commit
lefthook run pre-push
```

## Environment Variables

- `PORT` - Server port (default: 3000)

## Architecture

- **Backend**: Go HTTP server serving API routes and embedded frontend
- **Frontend**: SvelteKit SPA with static adapter
- **Routing**:
  - `/api/*` → Go API handlers
  - `/*` → Embedded SvelteKit frontend (with fallback to `index.html` for SPA routing)

## Tools & Configuration

- **Package Manager**: Bun (faster than npm/yarn)
- **Frontend Linting/Formatting**: Biome (configured in `frontend/biome.json`)
- **Backend Linting**: golangci-lint (configured in `.golangci.yml`)
- **Git Hooks**: Lefthook (configured in `lefthook.yml`)
- **Build Automation**: Makefile (for Go commands)

## Notes

- The frontend build directory (`frontend/build/`) is gitignored and generated during build
- The `//go:generate` directives in `internal/frontend/embed.go` automate the frontend build process
- The embedded filesystem is read-only and served via `http.FileServer`
- Git hooks are automatically installed when you run `bun run setup:hooks`
- Biome will format code on save if configured in your editor
