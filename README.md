# Calculator

Full-stack calculator: a **Go** (stdlib only) REST backend and a **React + TypeScript** frontend.

## Technology versions

| Technology | Version |
|------------|---------|
| Go | 1.27.5 (`go.mod`: `go 1.27.5`) |
| golangci-lint | 2.16.0 |
| govulncheck | 1.11.0 |
| Node.js | 26.15.1 |
| npm | 11.21.3 |
| React / React DOM | ^19.3.1 |
| TypeScript | ~7.1.2 |
| Vite | ^8.4.5 |
| @vitejs/plugin-react | ^6.3.1 |
| oxlint | ^1.98.0 |

The backend has **no external Go dependencies** (standard library only).

## Prerequisites

- Go 1.27.5 or newer
- Node.js and npm (versions above)
- Optional, for the full quality gate: `golangci-lint` and `govulncheck`
  (`go install golang.org/x/vuln/cmd/govulncheck@latest`; see the golangci-lint docs for installing v2)
- Optional: a C compiler (gcc/clang) and `CGO_ENABLED=1`, required only by `go test -race`

## Running the backend

```powershell
cd calculator-backend

go build ./...                  # compile everything
go run ./cmd/server             
```

### Tests and quality gates

```powershell
cd calculator-backend

go test ./...                                   # unit tests
go test ./... '-coverpkg=./internal/...' -cover # tests + coverage (tests live in internal/*/tests/, so -coverpkg is needed)
go test ./... -race                             # with the race detector (needs CGO + a C compiler)

.\scripts\check.ps1             # full gate: gofmt, go vet, golangci-lint, tests (-race), govulncheck
.\scripts\check.ps1 -Target lint    # or: test | build | check
```

> **Known limitation:** on machines without a C compiler, `go test -race` fails with
> `-race requires cgo; enable cgo by setting CGO_ENABLED=1`. Run the tests without `-race` there,
> or install gcc/clang (e.g. MinGW-w64) and set `CGO_ENABLED=1`.

## Running the frontend

```powershell
cd calculator-frontend

npm install                     # install dependencies
npm run dev                     # dev server (Vite default: http://localhost:5173)
npm run build                   # type-check + production build into dist/
npm run preview                 # serve the production build locally
```

The frontend is intended to reach the backend through a dev proxy (`/api` → `http://localhost:8080`)
or a `VITE_API_URL` variable. Neither is wired up yet.

## Backend contract

### 1. Domain contract (implemented)

Package `calculator-backend/internal/calculator`. It depends on the
standard library only and knows nothing about HTTP.

#### Operations

| Operation | Constant | Arity | Meaning |
|-----------|----------|-------|---------|
| `add` | `OpAdd` | binary | `a + b` |
| `subtract` | `OpSubtract` | binary | `a - b` |
| `multiply` | `OpMultiply` | binary | `a * b` |
| `divide` | `OpDivide` | binary | `a / b` |
| `power` | `OpPower` | binary | `a` raised to `b` |
| `percentage` | `OpPercentage` | binary | `a` percent of `b`, i.e. `a * b / 100` (e.g. `percentage(50, 200) = 100`) |
| `sqrt` | `OpSqrt` | unary | square root of `a` |

Operations are resolved by name through a registry (Strategy / Open-Closed); adding one means adding a
registry entry, not editing a `switch`.

All operands and results are `float64`. Results are subject to normal floating-point precision
(for example `0.1 + 0.2` is `0.30000000000000004`); clients should round for display.

#### Service facade

```go
svc := calculator.NewService()
result, err := svc.Calculate(calculator.OpDivide, &a, &b) // a, b are *float64
```

- Unknown operation → `ErrUnknownOperation`.
- Operand `a` is **always required**; a missing `a` → `ErrInvalidInput`.
- Binary operations **require `b`**; a missing `b` → `ErrInvalidInput`.
- `sqrt` does **not** need `b`; if `b` is supplied it is **ignored** (not an error).
- Errors from operations are wrapped with the operation name (e.g. `divide: division by zero`); use `errors.Is`.
- Error messages are lowercase, contain no PII, and never echo user-supplied input.

#### Errors and edge cases

| Sentinel | Message | Raised when |
|----------|---------|-------------|
| `ErrInvalidInput` | `invalid input` | an operand is `NaN` or `±Inf`; a required operand is missing; the result is `NaN` (e.g. a negative base with a fractional exponent such as `(-8)^(1/3)`) |
| `ErrDivisionByZero` | `division by zero` | `divide` with a zero divisor (including `-0`, so `1/0` and `0/0` both fail); `power` with base `0` and a negative exponent (`0^-1`) |
| `ErrNegativeSqrt` | `square root of a negative number` | `sqrt` of a negative number (`sqrt(-1)`); `sqrt(0)` is valid and returns `0` |
| `ErrOverflow` | `result overflows float64` | the result is `±Inf` (e.g. `MaxFloat64 * 2`, `10^400`) |
| `ErrUnknownOperation` | `unknown operation` | the operation name is not registered |

Additional guarantees:

- `NaN` and `±Inf` are **never returned** as results; they always become an error.
- `-0` results are normalized to `+0`.
- On error the returned value is always `0`.

### 2. HTTP contract

Implemented in `internal/http` (Go package `httpapi`), standard library only (`net/http`, Go 1.22+ routing).
Tests live in `internal/http/tests/` and `internal/calculator/tests/` (black-box, public API only).
The router is **not wired into `cmd/server` yet**. Every response, including errors, 404 and 405, is JSON
with `Content-Type: application/json`.

#### `POST /api/v1/calculate`

```json
// request
{ "operation": "add", "a": 1, "b": 2 }

// success – 200
{ "result": 3 }

// error – 4xx/5xx
{ "error": "division by zero" }
```

- `operation` and `a` are required. `b` is required for binary operations and optional for `sqrt`
  (ignored if sent). A missing field is told apart from an explicit `0`: `{"operation":"sqrt","a":0}` is valid.
- Error messages are stable and client-safe: domain errors return the sentinel message
  (e.g. `division by zero`), never the wrapped internal text.

| Status | When | Example `error` |
|--------|------|-----------------|
| `200` | success | – |
| `400` | malformed JSON, empty body, non-object body, unknown field, wrong field type or out-of-range number, more than one JSON document, missing `operation` or `a` | `malformed json body`, `field a is required` |
| `400` | domain errors: `ErrDivisionByZero`, `ErrNegativeSqrt`, `ErrInvalidInput` (includes missing `b` on a binary operation), `ErrOverflow`, `ErrUnknownOperation` | `division by zero`, `unknown operation` |
| `404` | unknown route (including a trailing slash) | `not found` |
| `405` | wrong method, with an `Allow` header | `method not allowed` |
| `413` | body above the limit (default **1 MiB**, configurable with `WithMaxBodyBytes`) | `request body too large` |
| `415` | `Content-Type` is not `application/json` (charset parameters are accepted) | `content type must be application/json` |
| `500` | unexpected error; always the generic message | `internal server error` |

#### Health probes

- `GET /healthz` → `200 {"status":"healthy"}`
- `GET /readyz` → `200 {"status":"ready"}`

#### Composition

`NewRouter(calc, opts...)` takes a one-method `Calculator` interface (satisfied by `*calculator.Service`) and
options `WithMaxBodyBytes(n)` and `WithMiddleware(...)`. `Middleware` is `func(http.Handler) http.Handler` and
`Chain(h, mws...)` applies the first one as the outermost.

#### Planned

- Middlewares: panic recovery, CORS (env-configurable), request logging.
- Configuration via environment variables: server port, CORS, `LOG_LEVEL`, `LOG_CONSOLE`.
- Every JSON response logged (structured JSON plus an equivalent console line) with a per-request ID
  (`X-Request-ID`).
