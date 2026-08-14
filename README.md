# Go + SvelteKit Embedded Starter

A compact example of a Go API and SvelteKit frontend shipped as a single binary.

The application provides an in-memory todo list. SvelteKit produces a static frontend, Go embeds the generated files and Chi serves the UI and JSON API from one process.

## What it demonstrates

- Go and Chi HTTP API
- SvelteKit 5 frontend with TypeScript and Tailwind CSS
- Static frontend assets embedded with `go:embed`
- SPA fallback routing from the Go server
- A single deployment artifact

## Requirements

- Go 1.25 or later
- Bun 1.3 or later

## Run locally

Install the frontend dependencies once:

```bash
bun install --cwd frontend --frozen-lockfile
```

Build the frontend and start the Go server:

```bash
make run
```

Open [http://localhost:3000](http://localhost:3000). Set `PORT` to use a different port.

## Build

```bash
make build
./go-svelte-embedded
```

The build target generates `frontend/build/` before compiling the Go binary.

## API

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/api/todos` | List todos |
| `POST` | `/api/todos` | Create a todo |
| `PUT` | `/api/todos/{id}` | Update a todo |
| `DELETE` | `/api/todos/{id}` | Delete a todo |

Todo data is held in memory and resets when the process restarts. This repository is a deployment-pattern example, not a production persistence layer.

## Verify

```bash
make verify
```

This checks the Svelte and TypeScript sources, builds the frontend, checks Go formatting, runs `go vet`, executes the Go tests and compiles the server.

## Project structure

```text
cmd/server/       Go application entry point
frontend/         SvelteKit application and embedded build output
internal/api/     Todo API handler
```

## License

Apache License 2.0. See [LICENSE](LICENSE).
