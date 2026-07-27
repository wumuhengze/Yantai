# AGENTS.md — Yantai Framework

## Quick Facts

- **Module**: `github.com/wumuhengze/Yantai`
- **Go**: 1.26.4 (requires Go 1.22+ `net/http` ServeMux path params)
- **Status**: pre-implementation (DESIGN.md is the reference architecture)

## Architecture Constraints

### Dependency Graph (must follow)
```
config → log → db/cache → crud
response, errors, validate → ZERO framework internal deps
middleware → router → server → app
```
- `app` is the only package allowed to import everything.
- `response`, `errors`, `validate` must not import any other framework package. Users can import them standalone.
- `crud` is optional; core packages must not depend on it.

### Standard-Library-First Rules
- **Routing**: Gin is the HTTP framework, replacing the earlier `net/http` ServeMux plan.
- **Logging**: `go.uber.org/zap` + `lumberjack` for structured logging with rotation. See `log/` package.
- **JSON**: `encoding/json` by default. `bytedance/sonic` is an opt-in replace for gateway-like workloads. Framework code must work with stdlib `encoding/json`.
- **Handler signatures**: stay close to standard `http.HandlerFunc`. Do not force users to return framework-specific types from handlers.

## Commands

```bash
# Standard Go tooling (no Makefile or task runner exists yet)
go test ./...          # all tests
go test ./errors/      # single package
go build ./...         # verify compilation
go vet ./...           # static analysis
```

## Testing Conventions

- Tests co-located in each package (`foo_test.go` alongside `foo.go`).
- Use `stretchr/testify` for assertions (community standard).
- Use `go.uber.org/mock` for mocks (official gomock successor).
- No integration test dependencies exist yet.

## Key Design Decisions

- **Error codes** are 5-digit: first 3 = HTTP status, last 2 = sub-code. `BusinessError` implements `error` and is caught by middleware to auto-map HTTP status.
- **Response helpers** are functions (`response.JSON(w, r, data)`), not return values — keeps handlers as standard `http.HandlerFunc`.
- **Config** uses viper with env var auto-mapping (`APP_SERVER_PORT` → `server.port`).
- **DB** wraps GORM only for connection lifecycle + observability; users call `app.DB().Where(...)` directly. Framework does not wrap query methods.
- **CLI scaffold** (`cmd/yantai/`) is independent from the core library. Framework must work without it.

## References

- Architecture design: `DESIGN.md`
- Module definition: `go.mod`
