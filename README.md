# go_boilerplate

A minimal Go HTTP boilerplate built with the standard library only — no external dependencies. It ships with a health check endpoint, an in-memory notes CRUD API, and a small middleware stack (request IDs, request logging, JSON content type).

## Project overview

- **Language:** Go (module `github.com/AnkitKumar82/go_boilerplate`, requires Go 1.20+)
- **Dependencies:** none — standard library only
- **Features:**
  - `GET /health` health check
  - In-memory notes CRUD API under `/api/v1/notes` (concurrency-safe store, sequential numeric IDs)
  - Middleware: `X-Request-ID` propagation/generation, request logging with duration, `Content-Type: application/json` on responses

## Prerequisites

- [Go 1.20 or newer](https://go.dev/dl/) (the version declared in `go.mod`)

No external modules are required; `go mod download` has nothing to fetch.

## Project structure

```
.
├── main.go                     # Entrypoint: reads PORT env var, wires the mux, starts the HTTP server
├── main_test.go                # Tests for normalizePort
├── controllers/
│   ├── initialize.go            # InitialzeControllers(mux) — registers all routes with the middleware stack
│   ├── health.go               # GET /health handler
│   ├── notes.go                # Notes CRUD HTTP handler (/api/v1/notes)
│   ├── store.go                # NoteStore: concurrency-safe in-memory store with sequential IDs
│   ├── middlewares.go          # RequestIDMiddleware, LoggingMiddleware, CustomHeaderMiddleware
│   ├── controllers_test.go      # Controller tests
│   ├── notes_test.go           # Notes API tests
│   └── requestid_test.go       # Request ID middleware tests
├── go.mod                      # Go module definition (go 1.20)
├── LICENSE
└── .gitignore
```

## Installation and setup

```bash
git clone https://github.com/AnkitKumar82/go_boilerplate.git
cd go_boilerplate
go build ./...
```

That's it — there are no external dependencies to install.

## Running the server

Run directly with:

```bash
go run .
```

or build a binary and run it:

```bash
go build -o go_boilerplate .
./go_boilerplate        # Linux/macOS
go_boilerplate.exe      # Windows
```

The server listens on **port 8080 by default**. Override the port with the `PORT` environment variable (see below).

## Environment variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT`   | `8080` | Port the HTTP server listens on. Both `3000` and `:3000` forms are accepted. |

Examples:

```bash
# Linux / macOS / Git Bash
PORT=3000 go run .

# Windows (cmd)
set PORT=3000
go run .

# Windows (PowerShell)
$env:PORT="3000"
go run .
```

Note: `.env` files are gitignored, but the application does not load any `.env` file itself — set `PORT` as a plain shell environment variable.

## Available API endpoints

All responses use `Content-Type: application/json`. Error responses always have the shape `{"error": "message"}`.

| Method | Path | Success | Description |
|--------|------|---------|-------------|
| GET    | `/health` | `200` | Health check. Returns `{"status":"ok"}`. |
| GET    | `/api/v1/notes` | `200` | List all notes as a JSON array (`[]` when empty), sorted numerically by ID. |
| POST   | `/api/v1/notes` | `201` | Create a note. Body: `{"title": "...", "content": "..."}` (both required, trimmed). |
| GET    | `/api/v1/notes/{id}` | `200` | Fetch a note by ID. |
| PUT    | `/api/v1/notes/{id}` | `200` | Replace an existing note. Body: `{"title": "...", "content": "..."}`. |
| DELETE | `/api/v1/notes/{id}` | `204` | Delete a note (no response body). |

Error behavior:

- `404 {"error":"note not found"}` — unknown note ID, or a nested path such as `/api/v1/notes/1/2`.
- `400 {"error":"invalid JSON body"}` — malformed request body on POST/PUT.
- `400 {"error":"title and content are required"}` — missing or empty `title`/`content` on POST/PUT.
- `405 {"error":"method not allowed"}` — unsupported method; the response includes an `Allow` header listing the allowed methods.
- Request bodies on the notes endpoints are capped at 1 MiB.

Note shape:

```json
{
  "id": "1",
  "title": "First note",
  "content": "Hello world",
  "createdAt": "2024-01-01T12:00:00Z",
  "updatedAt": "2024-01-01T12:00:00Z"
}
```

Every response carries an `X-Request-ID` header. A client-supplied `X-Request-ID` is reused only if it matches `[A-Za-z0-9-_.]{1,128}`; otherwise a new 32-character cryptographically random hex ID is generated (this guards against log injection).

## Running tests

```bash
go test ./...
```

For verbose output:

```bash
go test -v ./...
```

## Adding a new controller and registering routes

1. Create a new file in `controllers/`, e.g. `controllers/widgets.go`, and implement an `http.Handler` (or a plain `http.HandlerFunc`):

   ```go
   package controllers

   import "net/http"

   func WidgetsGet(w http.ResponseWriter, req *http.Request) {
       w.Write([]byte(`{"widgets":"ok"}`))
   }
   ```

2. Register the route in `InitialzeControllers` in `controllers/initialize.go`, wrapping the handler with the existing middleware stack (`RequestIDMiddleware` → `LoggingMiddleware` → `CustomHeaderMiddleware`):

   ```go
   func InitialzeControllers(mux *http.ServeMux) {
       // ... existing routes ...
       mux.Handle("/api/v1/widgets", RequestIDMiddleware(LoggingMiddleware(CustomHeaderMiddleware(http.HandlerFunc(WidgetsGet)))))
   }
   ```

   Note the function name is `InitialzeControllers` (as spelled in the existing code) — match it when editing.

3. Add tests in `controllers/` following the existing `*_test.go` files, then run `go test ./...`.

## Example HTTP requests

Health check:

```bash
curl http://localhost:8080/health
# {"status":"ok"}
```

Create a note:

```bash
curl -X POST http://localhost:8080/api/v1/notes \
  -H "Content-Type: application/json" \
  -d '{"title": "First note", "content": "Hello world"}'
# 201 Created
# {"id":"1","title":"First note","content":"Hello world","createdAt":"...","updatedAt":"..."}
```

List notes:

```bash
curl http://localhost:8080/api/v1/notes
# [{"id":"1","title":"First note","content":"Hello world","createdAt":"...","updatedAt":"..."}]
```

Fetch a note:

```bash
curl http://localhost:8080/api/v1/notes/1
# {"id":"1","title":"First note","content":"Hello world","createdAt":"...","updatedAt":"..."}
```

Update a note:

```bash
curl -X PUT http://localhost:8080/api/v1/notes/1 \
  -H "Content-Type: application/json" \
  -d '{"title": "Updated", "content": "New content"}'
# 200 OK
```

Delete a note:

```bash
curl -X DELETE http://localhost:8080/api/v1/notes/1
# 204 No Content (empty body)
```

Error case — missing note:

```bash
curl -i http://localhost:8080/api/v1/notes/999
# HTTP/1.1 404 Not Found
# {"error":"note not found"}
```

## License

See [LICENSE](LICENSE).