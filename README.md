# Calculator

Full-stack calculator: a **Go** (stdlib only) REST backend and a **React + TypeScript** frontend.

## Introduction

The first step in building this app was meticulous planning. Using the reasoning capabilities of **Claude Sonnet 5.5**, we produced a detailed specification and a structure to follow ([`instructions.md`](instructions.md)). With that foundation in place, the backend and frontend prompts were executed against those instructions, so the implementation follows the planned architecture, conventions and quality gates from the start.

Every prompt followed the same structure, to keep each build step clear and verifiable:

1. **Context**: what already exists and the relevant parts of the plan.
2. **Task**: the specific change to implement.
3. **Behavior to preserve**: existing behavior that must not break.
4. **Definition of done**: the checks that confirm the step is complete (build, tests, lint).

The full list of prompts used is documented in the `prompts-[tech]` files (for example, one for the backend and one for the frontend).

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


## Setup (environment file)

**Before running anything**, create the `.env` file at the repository root by copying the example:

```powershell
Copy-Item .env.example .env
```

This single `.env` is shared by the backend and the frontend:

```dotenv
PORT=8080
CORS_ALLOWED_ORIGINS=http://localhost:5173
SERVICE_VERSION=0.1.0

# Frontend (Vite only exposes VITE_-prefixed variables to the browser bundle)
VITE_API_URL=/api
```

| Variable | Used by | Purpose |
|----------|---------|---------|
| `PORT` | Backend | Port the API listens on (`8080`). |
| `CORS_ALLOWED_ORIGINS` | Backend | Browser origins allowed to call the API. |
| `SERVICE_VERSION` | Backend | Version reported by the service. |
| `VITE_API_URL` | Frontend | API base URL (`/api` uses the Vite proxy). See [API configuration](#api-configuration). |

### Running the app (PowerShell)

Use two terminals, both starting at the repository root, after creating the `.env` above.

```powershell
# Terminal 1 – backend
cd calculator-backend
go run ./cmd/server
```

```powershell
# Terminal 2 – frontend
cd calculator-frontend
npm install        # first time only
npm run dev
```

Open <http://localhost:5173>. Check the proxy without the browser:

```powershell
Invoke-RestMethod -Method Post -Uri http://localhost:5173/api/v1/calculate `
  -ContentType 'application/json' -Body '{"operation":"add","a":1,"b":2}'
```

The response body is `{"result":3}`.

Every request made by the UI also shows up in the backend console and structured log. Stop each server
with `Ctrl+C`.


## Backend

```powershell
cd calculator-backend

go build ./...                  # compile everything
go run ./cmd/server             
```

### API docs (Swagger)

While the backend is running, it serves its own interactive documentation, relative to the address it is
reachable at (`http://<host>:<PORT>`):

| Route | Content |
|-------|---------|
| `/docs` | Swagger UI, to explore and try the endpoints. |
| `/openapi.yaml` | The raw OpenAPI specification, embedded in the binary from `calculator-backend/docs/openapi.yaml`. |

For a local run with the default `PORT=8080`, that is <http://localhost:8080/docs>. The startup banner also
prints the exact docs URL for the running instance.

Both routes accept only `GET`. The Swagger UI assets are loaded from a CDN, so `/docs` needs internet access.

### Tests and quality gates

```powershell
cd calculator-backend

go test ./...                                   # unit tests
go test ./... '-coverpkg=./internal/...' -cover # tests + coverage (tests live in internal/*/tests/, so -coverpkg is needed)
go test ./... -race                             # with the race detector (needs CGO + a C compiler)

.\scripts\check.ps1             # full gate: gofmt, go vet, golangci-lint, tests (-race), govulncheck
.\scripts\check.ps1 -Target lint    # or: test | build | check
```

## Frontend

A single-page calculator in `calculator-frontend/` (React 19 + TypeScript + Vite). The UI does **no
arithmetic**: it builds a request, sends it to the backend and shows what comes back.

### Scripts

Run everything from `calculator-frontend/`:

```powershell
cd calculator-frontend

npm install                     # install dependencies
npm run dev                     # dev server with HMR: http://localhost:5173
npm run build                   # type-check (tsc -b) + production build into dist/
npm run preview                 # serve dist/ locally: http://localhost:4173 (run build first)

npm test -- --run               # run the tests once (plain `npm test` starts Vitest in watch mode)
npm run test:coverage           # tests + v8 coverage (text table; HTML report in coverage/)
npm run lint                    # oxlint; prints nothing besides the header when there are no findings
```

### API configuration

The client calls `POST {base}/v1/calculate`, where `{base}` is resolved like this:

1. `VITE_API_URL`, if set and not blank (trailing slashes are removed);
2. otherwise `/api`.

The single `.env` lives at the **repository root**, shared with the backend (`envDir: '..'` in
`vite.config.ts`); see [Setup](#setup-environment-file).

| Mode | `VITE_API_URL` | Result |
|------|----------------|--------|
| Proxy (default) | `/api` or unset | The browser calls its own origin; Vite forwards `/api` to `http://localhost:8080`. No CORS involved. |
| Direct | e.g. `http://localhost:8080/api` | The browser calls the backend directly, so the page origin must be listed in the backend's `CORS_ALLOWED_ORIGINS` (`http://localhost:5173` by default). |

- **Vite proxy:** `server.proxy` in `vite.config.ts` maps `/api` → `http://localhost:8080`. It applies to
  `npm run dev` and to `npm run preview`. The target is fixed in that file: if you change the backend
  `PORT`, update it there too.
- `VITE_API_URL` is read when Vite starts (`dev`) or builds (`build`), so restart the dev server or rebuild
  after changing it.
- The preview server runs on `http://localhost:4173`, which is **not** in the default
  `CORS_ALLOWED_ORIGINS`; with a direct `VITE_API_URL` add that origin, or just keep using the proxy.
- The client aborts a request after 10 s.


### Supported operations

| Key | Operation sent | Arity | Meaning |
|-----|----------------|-------|---------|
| `+` | `add` | binary | `a + b` |
| `−` | `subtract` | binary | `a - b` |
| `×` | `multiply` | binary | `a * b` |
| `÷` | `divide` | binary | `a / b` |
| `xʸ` | `power` | binary | `a` raised to `b` |
| `%` | `percentage` | binary | `a` percent of `b` = `a * b / 100` |
| `√` | `sqrt` | unary | square root of `a` |

Other keys: `C` (clear), `⌫` (backspace), `±` (toggle sign), `.` (decimal point), `=` (evaluate).

- **Percentage** follows the backend definition ("`a` percent of `b`"). It is typed like any other binary
  operator: `50 % 200 =` sends `{"operation":"percentage","a":50,"b":200}` and shows `100`. It is **not**
  the "divide the current value by 100" key of pocket calculators.
- **Square root** is the only unary operation: it is sent immediately for the value on the display
  (`√(16) =` → `4`), with no `b`.
- **sqrt of a negative number** is not blocked by the UI. `√` of `-1` is sent as-is and the backend's
  message (`square root of a negative number`) is shown. The same goes for division by zero, overflow
  and every other domain rule: only the backend decides.
- **float64:** operands and results are JSON numbers, i.e. IEEE-754 doubles in JavaScript as in the
  backend's `float64`, so both sides have the same precision. The UI shows the result exactly as received
  and does **not** round it (`0.1 + 0.2` shows `0.30000000000000004`, as documented for the backend).
  Results that are not finite numbers are never displayed.
- **Local validation is about format only:** an empty operand, a lone `.`, a malformed number or an
  exponent too large for a finite number is rejected before any request. Typed numbers are limited to 15
  digits, and `-0` is normalised to `0`.
- **Chaining:** `7 + 2 ×` first asks the backend for `7 + 2`, then uses the result as the left operand
  of `×`. While a request is in flight, new input is ignored.
- **Keyboard:** digits, `.` / `,`, `+ - * / ^ %`, `x` (multiply), `Enter` / `=` (evaluate), `Backspace`
  and `Escape` (clear).


### Design decisions

- **The backend is the source of truth.** The frontend never computes a result and never duplicates
  domain rules; it stores the backend's result or error message. This keeps percentage, sqrt and
  float64 behaviour identical to the documented backend contract.
- **Reducer + hook for state.** `calculatorReducer` is a pure state machine (entering first operand →
  operator selected → entering second operand → loading → result / error) and is tested without React.
  `useCalculator` connects it to the API client: it sends the request the reducer prepared and reports
  success or failure, so every outcome (success, backend error, network error, timeout) leaves `loading`.
  The request is aborted on unmount.
- **Native, typed `fetch`.** No HTTP library. `createCalculatorClient` wraps `fetch` with a timeout and
  abort support, validates the status and the shape of the body, and throws a typed `CalculatorError`
  (`request`, `server`, `invalid_response`, `network`, `timeout`, `aborted`).
- **Testable props and components.** Components receive data and callbacks through props and hold no
  calculator rules; `Calculator` accepts an optional `client`, so tests inject a mocked API client.
- **Responsive, mobile-first CSS.** Base styles target small screens and `min-width: 40em` media queries
  enlarge the layout; interactive elements are at least 44 px (`--touch-target`); `prefers-reduced-motion`
  and `forced-colors` are respected. The light/dark theme is applied as `data-theme` on `<html>` and the
  explicit choice is stored in `localStorage` (`calculator-theme`); otherwise the system preference is used.
- **Accessibility and keyboard support.** Real `<button type="button">` elements with descriptive
  `aria-label`s (`divide`, `square root`, `equals`, …), visible `:focus-visible` styles, a polite live
  region for the value and for errors, `aria-busy` while loading, errors conveyed by text and icon (not
  just colour), and full physical keyboard support (see above).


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

