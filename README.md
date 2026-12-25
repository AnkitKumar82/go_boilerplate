# Go HTTP boilerplate

A minimal HTTP service built with Go's standard library. It sets up a request
mux, wraps the health handler with logging and a JSON content type, and starts an
HTTP server. It has no third-party dependencies.

## Get started

Install Go 1.20 or newer, then clone and run the project:

```sh
git clone https://github.com/AnkitKumar82/go_boilerplate.git
cd go_boilerplate
go run .
```

By default the server listens on port 8080 on all interfaces. Set `PORT` to a
listen address accepted by Go's HTTP server, such as `:9090` or
`127.0.0.1:9090`, rather than the bare number `9090`. For example, to listen
only on loopback:

```sh
PORT=127.0.0.1:9090 go run .
```

In PowerShell, set the address before starting the server:

```powershell
$env:PORT = '127.0.0.1:9090'
go run .
```

## Try the API

The current example exposes `GET /v1/health`. In a second terminal, call it
at the port you started the server on:

```sh
curl -i http://127.0.0.1:8080/v1/health
```

With the default address the request returns HTTP 200 with
`Content-Type: application/json` and the following body:

```json
{"message":"health check successfull"}
```

## Project layout

- `main.go`: reads the listen address, creates the mux, and starts the server.
- `controllers/initialize.go`: registers routes with the mux.
- `controllers/health.go`: implements the health handler.
- `controllers/middlewares.go`: provides request logging and the JSON header.
- `go.mod`: declares the module and its minimum Go version.

## Run checks

```sh
go test ./...
go vet ./...
```

The starter currently has no Go test files; the test command still compiles
the packages. Use the health request above as a smoke test.

## Add a controller

For example, add `controllers/ping.go`:

```go
package controllers

import "net/http"

func ping(w http.ResponseWriter, _ *http.Request) {
    _, _ = w.Write([]byte(`{"message":"pong"}`))
}
```

Inside the existing `InitialzeControllers` function in
`controllers/initialize.go`, keep the health route and register the new
handler on the same mux:

```go
mux.Handle("/v1/ping", LoggingMiddleware(CustomHeaderMiddleware(http.HandlerFunc(ping))))
```

Restart the server, then try `curl -i http://127.0.0.1:8080/v1/ping`. This path
is only available after you add the handler and route.
