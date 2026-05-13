---
name: go-new-service
description: "Scaffold a modern Go HTTP service: main.go with graceful shutdown, slog setup, 1.22+ ServeMux with method routing, ReadHeaderTimeout, and a run() error wrapper."
---

# Scaffold Go HTTP Service

## When to Use

When creating a new Go HTTP service or rewriting an old `http.ListenAndServe(...)`-style server.

## Instructions

1. Create the binary at `cmd/<name>/main.go`. Internal packages go under `internal/`.

2. `main()` is a thin wrapper:

   ```go
   func main() {
       if err := run(); err != nil {
           slog.Error("fatal", "err", err)
           os.Exit(1)
       }
   }
   ```

3. `run() error` does:
   - Set the default slog handler (JSON for production, text for local).
   - Build a `context.Context` from `signal.NotifyContext(... SIGINT, SIGTERM)`.
   - Wire dependencies (config, store, handler).
   - Construct `&http.Server{Addr, Handler, ReadHeaderTimeout: 5 * time.Second}`.
   - Run `ListenAndServe` in a goroutine sending to `errCh`.
   - Select on `ctx.Done()` (graceful shutdown) or `errCh`.
   - On shutdown, call `srv.Shutdown(shutdownCtx)` with a separate timeout.

4. Routing uses stdlib `http.NewServeMux` with method+path:

   ```go
   mux := http.NewServeMux()
   mux.HandleFunc("GET /users/{id}", h.GetUser)
   mux.HandleFunc("POST /users", h.CreateUser)
   ```

5. Middleware is `func(http.Handler) http.Handler`. Chain by wrapping.

6. Handlers read path values with `r.PathValue("id")` and pass `r.Context()` to downstream calls.

7. Add a `go.mod` with the current Go version (`go 1.24` or higher) and the `tool` directive if dev tools are pinned.

8. Do not import `gorilla/mux`, `chi`, or `gin` unless the project already uses one. Stdlib is enough for new code.

9. Never use `http.HandleFunc(...)` on the default mux. Build your own.

10. Always include `handler_test.go` next to the handler with `httptest` smoke tests for the routes. Go puts tests alongside source, never in a separate `tests/` directory.

## Files to Generate

- `cmd/<name>/main.go`
- `internal/handler/handler.go`
- `internal/handler/handler_test.go` (tests live next to the code, never in a separate `tests/` directory)
- `go.mod` (declare Go version)
- `Makefile` with `build`, `test`, `lint`, `run` targets (optional)
- `.golangci.yml` with `errcheck`, `govet`, `staticcheck`, `errorlint`, `bodyclose`, `contextcheck` enabled (optional)
