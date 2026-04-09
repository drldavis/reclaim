# Plan: Task 3 — Go API Scaffolding

## Context
Tasks 1 and 2 established local dev tooling and Railway infrastructure. The repo currently has a placeholder `cmd/api/main.go` (empty `main()`), a `db/migrations/` directory, and no Go module. This task wires up the real API skeleton: `go mod init`, the full internal package layout, an Echo router, Clerk JWT middleware, a `/health` endpoint, structured logging via `log/slog`, graceful shutdown, and a multi-stage `Dockerfile`. The store layer (sqlc) and real DB upserts land in task 5; the middleware will stub those calls with TODOs.

---

## Step 1 — Initialize Go Module

Run from repo root:

```bash
go mod init github.com/drldavis/reclaim
```

Then add all required dependencies:

```bash
go get github.com/labstack/echo/v4@latest
go get github.com/clerk/clerk-sdk-go/v2@latest
go get github.com/clerk/clerk-sdk-go/v2/jwt@latest
go get github.com/joho/godotenv@latest
```

`go.sum` is generated automatically. Commit both `go.mod` and `go.sum`.

---

## Step 2 — Directory Layout

Create all directories (empty packages with a single `.go` file or `doc.go` to keep them from being pruned by `go mod tidy`):

```
cmd/api/            main.go
internal/
  middleware/       auth.go
  handler/          health.go
  service/          (placeholder — populated in later tasks)
  store/            (placeholder — populated in task 5)
db/
  migrations/       (already exists)
  queries/          (placeholder — populated in task 5)
Dockerfile
```

For directories that have no real code yet (`service/`, `store/`, `db/queries/`), add a `doc.go` with just a `package` declaration so the directory is tracked by git and the intent is clear:

```go
// Package service contains business logic for the Reclaim API.
// Populated in later tasks.
package service
```

---

## Step 3 — `internal/middleware/auth.go`

**Package:** `package middleware`

**Purpose:** Clerk JWT validation and context injection. The store upsert is stubbed with a TODO until task 5.

**Key types:**

```go
const (
    ContextKeyTenantID = "tenantID"
    ContextKeyUserID   = "userID"
)

// TenantIDFromCtx retrieves the resolved tenant UUID from the Echo context.
func TenantIDFromCtx(c echo.Context) (string, bool)

// UserIDFromCtx retrieves the resolved user UUID from the Echo context.
func UserIDFromCtx(c echo.Context) (string, bool)
```

**Middleware function signature:**

```go
// Auth validates the Clerk JWT on every request and injects tenantID/userID into the context.
func Auth(next echo.HandlerFunc) echo.HandlerFunc
```

**Implementation outline for `Auth`:**

1. Read `Authorization` header via `c.Request().Header.Get("Authorization")`; if missing or not `Bearer <token>`, return `echo.NewHTTPError(http.StatusUnauthorized, "missing or invalid token")`.
2. Call `clerkjwt.Verify(c.Request().Context(), token)` (from `github.com/clerk/clerk-sdk-go/v2/jwt`) — returns `*clerk.SessionClaims` or an error; on error return `echo.NewHTTPError(http.StatusUnauthorized, "invalid token")`.
3. Extract `claims.Subject` (Clerk user ID) and `claims.ActiveOrganizationID` (Clerk org ID).
4. `// TODO(task-5): upsert user and tenant records via store; for now, pass Clerk IDs directly.`
5. Set `tenantID = orgID` (or `sub` if org is empty) and `userID = sub` as placeholders until the DB layer exists.
6. Attach to Echo context via `c.Set(ContextKeyTenantID, tenantID)` and `c.Set(ContextKeyUserID, userID)`, then call `next(c)`.

Echo's default error handler serializes `*echo.HTTPError` to JSON automatically — no custom `writeUnauthorized` helper needed.

**Clerk SDK initialization** — the SDK reads `CLERK_SECRET_KEY` from the environment automatically when `clerk.SetKey` is called. Do this once in `main.go`, not in the middleware itself.

---

## Step 4 — `internal/handler/health.go`

**Package:** `package handler`

```go
// Health handles GET /health. No auth required.
func Health(c echo.Context) error {
    return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}
```

---

## Step 5 — `cmd/api/main.go`

Replace the placeholder with the real entry point.

**Responsibilities:**
- Load `.env.local` via `godotenv` (dev only — Railway injects vars directly in prod; `godotenv.Load` is a no-op when the file doesn't exist if called with `godotenv.Load(".env.local")` — wrap in an `os.IsNotExist` check or use `godotenv.Overload` only in dev)
- Call `clerk.SetKey(os.Getenv("CLERK_SECRET_KEY"))` to initialize the Clerk SDK
- Build the Echo router
- Mount routes (see below)
- Start Echo on the port from `PORT` env var (Railway sets this; default to `8080` locally)
- Listen for `SIGTERM`/`SIGINT` and call `e.Shutdown(ctx)` with a 10-second deadline

**Router setup:**

```go
e := echo.New()
e.HideBanner = true

// Global middleware
e.Use(echomiddleware.RequestLoggerWithConfig(echomiddleware.RequestLoggerConfig{
    LogStatus:    true,
    LogMethod:    true,
    LogURI:       true,
    LogLatency:   true,
    LogRequestID: true,
    LogError:     true,
    HandleError:  true,
    LogValuesFunc: func(c echo.Context, v echomiddleware.RequestLoggerValues) error {
        level := slog.LevelInfo
        if v.Error != nil {
            level = slog.LevelError
        }
        slog.LogAttrs(c.Request().Context(), level, "request",
            slog.String("method", v.Method),
            slog.String("uri", v.URI),
            slog.Int("status", v.Status),
            slog.Duration("latency", v.Latency),
            slog.String("request_id", v.RequestID),
            slog.Any("error", v.Error),
        )
        return nil
    },
}))
e.Use(echomiddleware.Recover())

// Unprotected routes
e.GET("/health", handler.Health)

// Protected routes — everything under /api/v1 requires a valid Clerk JWT
api := e.Group("/api/v1")
api.Use(middleware.Auth)
// Task 5+ handlers mounted here:
// api.GET("/claims", handler.ListClaims)
```

**Structured logging setup:**

```go
logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
    Level: slog.LevelInfo,
}))
slog.SetDefault(logger)
```

Log the listening address and any fatal startup errors via `slog.Error` + `os.Exit(1)`.

**Graceful shutdown sketch:**

```go
quit := make(chan os.Signal, 1)
signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
<-quit

ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()
if err := e.Shutdown(ctx); err != nil {
    slog.Error("server shutdown error", "err", err)
}
slog.Info("server stopped")
```

---

## Step 6 — `Dockerfile`

Multi-stage build. Final image contains only the compiled binary.

```dockerfile
# ---- build stage ----
FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /app/api ./cmd/api

# ---- final stage ----
FROM gcr.io/distroless/static-debian12
COPY --from=builder /app/api /api
# Railway injects PORT; default is not needed here — the binary reads $PORT
EXPOSE 8080
ENTRYPOINT ["/api"]
```

Notes:
- `CGO_ENABLED=0` is required for a fully static binary
- `-trimpath -ldflags="-s -w"` strips debug info for a smaller binary
- `distroless/static-debian12` is used instead of `scratch` because it includes CA certificates, which are required for the Clerk SDK's outbound HTTPS call to the JWKS endpoint at runtime

---

## Step 7 — Update `Makefile`

Add a `build` target and a `docker-build` target to the existing `Makefile`:

```makefile
build:
	go build ./...

docker-build:
	docker build -t reclaim-api .
```

---

## Verification

- [ ] `go mod init github.com/drldavis/reclaim` has been run; `go.mod` and `go.sum` exist
- [ ] `go build ./...` succeeds with no errors
- [ ] `GET /health` returns `{"status":"ok"}` with HTTP 200 and no `Authorization` header required
- [ ] A request to any `/api/v1/...` route with no `Authorization` header returns HTTP 401
- [ ] A request with an invalid/expired JWT returns HTTP 401
- [ ] A request with a valid Clerk JWT reaches the handler; log output shows `tenantID` and `userID` extracted from context (add a temporary debug log in `main.go` or a stub handler under `/api/v1/` if needed to confirm)
- [ ] `docker build -t reclaim-api .` completes successfully
- [ ] `docker run --rm -e CLERK_SECRET_KEY=... -e PORT=8080 reclaim-api` starts and `GET /health` responds from the container
- [ ] `SIGTERM` (or `Ctrl-C` locally) triggers graceful shutdown log message within 10 seconds
