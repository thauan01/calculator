# instructions.md — Agent Execution Plan (Full-Stack Calculator)

## Context
Follow the challenge described in [doc.md](./doc.md): React + TypeScript frontend, Go (REST) backend,
unit tests with coverage, README, and an optional Dockerfile. Target time: 2–4h.
Priorities: correctness, clarity, and maintainability; no extra features beyond those listed here.

## General Rules (apply to EVERY step)
- **Human validation gate:** at the end of each step, the agent MUST stop, present a short summary
  (what was done, files changed, commands run, test/lint results) and explicitly ask the human for
  validation (use the `ask_user` tool). The agent MUST NOT start the next step until the human
  approves. If the human requests changes, apply them and ask for validation again.
- Use the project skills: `go-expert` (backend) and `frontend-developer` (frontend).
- Small, verifiable changes; run tests/lint at the end of each step.
- No secrets in code. Only comment code that needs clarification.
- Save the prompts used to `PROMPTS.md` (required deliverable).

## Target Structure
```
/backend   (Go: cmd/server, internal/calculator, internal/http, internal/observability, tests)
/frontend  (Vite + React + TS + Vitest + Testing Library)
/docker-compose.yml, /Dockerfile(s), /README.md, /PROMPTS.md
```

## Step-by-Step

### Step 1 — Setup
1. Confirm versions: `go version`, `node -v`, `npm -v`.
2. `git init` and create `.gitignore` (node_modules, dist, coverage, binaries).
3. Create `PROMPTS.md` and record each relevant prompt.
4. **Ask for human validation.**

### Step 2 — Backend (Go): domain and HTTP API
1. `go mod init` in `/calculator-backend`; use only the stdlib (`net/http`, Go 1.22+ routing) to keep it simple.
2. Domain layer `internal/calculator`:
   - Pure functions: Add, Subtract, Multiply, Divide, Power, Sqrt, Percentage.
   - Sentinel errors: `ErrDivisionByZero`, `ErrNegativeSqrt`, `ErrInvalidInput`; handle NaN/Inf/overflow.
3. HTTP layer `internal/http`:
   - `POST /api/v1/calculate` with `{"operation":"add","a":1,"b":2}` → `{"result":3}`.
   - Errors: `{"error":"message"}` with 400 (invalid input/domain error) and default 405/404.
   - Validate JSON (required fields, `DisallowUnknownFields`, body size limit).
   - `GET /healthz`; recover middleware and CORS configurable via env.
4. `cmd/server/main.go`: port via env, graceful shutdown with context.
5. Tests: table-driven tests for calculator and handlers (`httptest`); edge cases
   (division by zero, negative sqrt, invalid JSON, unknown operation).
6. Verify: `go vet ./...`, `go test ./... -race -cover`, generate `coverage.out`.
7. **Ask for human validation.**

### Step 3 — Backend observability: response logging
Goal: publish **every JSON response** returned by the API in the logs, with an equivalent console log.

1. Create `internal/observability` using `log/slog` (JSON handler) as the structured logger.
2. Create a logging middleware that wraps `http.ResponseWriter` to capture the status code,
   the response headers of interest, the **full JSON response body**, and the latency.
3. Generate a request ID per request (accept `X-Request-ID` if present), include it in every log
   entry and return it in the `X-Request-ID` response header.
4. Log events (each one MUST have an equivalent console log):

   | Event                  | Structured log (slog JSON)                                   | Equivalent console log (stdout, human-readable)                        |
   |------------------------|--------------------------------------------------------------|------------------------------------------------------------------------|
   | Server start           | `msg=server started`, `port`, `version`                      | `[INFO] server started on :8080`                                       |
   | Request received       | `request_id`, `method`, `path`, request body (size-limited)  | `[REQ] <id> POST /api/v1/calculate {"operation":"add","a":1,"b":2}`    |
   | **Response published** | `request_id`, `status`, `latency_ms`, `response` (full JSON) | `[RES] <id> 200 3ms {"result":3}`                                      |
   | Error response         | same as above at `level=WARN`/`ERROR`, with `error`          | `[ERR] <id> 400 1ms {"error":"division by zero"}`                      |
   | Panic recovered        | `level=ERROR`, `panic`, stack trace                         | `[PANIC] <id> <message>`                                               |
   | Shutdown               | `msg=server shutting down`, `signal`                         | `[INFO] server shutting down (signal: interrupt)`                      |

5. Implement the console output as a second `slog.Handler` (or a small fan-out handler) so that
   every structured entry automatically produces its console equivalent — no log call may exist
   in only one of the two outputs.
6. Cap the logged body size (e.g. 4 KB, truncate with a marker) and never log secrets or headers
   such as `Authorization`.
7. Log level configurable via env (`LOG_LEVEL`); console output toggleable via env (`LOG_CONSOLE`, default on).
8. Tests: capture the logs with a buffer and assert that (a) each response body is logged exactly
   as returned, (b) the console line exists for each structured entry, (c) the request ID is
   consistent between request/response logs, (d) truncation works.
9. Verify: `go vet ./...`, `go test ./... -race -cover`; manually `curl` the API and inspect the logs.
10. **Ask for human validation.**

### Step 4 — Frontend (React + TS): foundation
1. `npm create vite@latest frontend -- --template react-ts`; add Vitest + Testing Library.
2. Structure: `api/` (typed fetch client), `hooks/useCalculator`, `types/`, `components/` (empty shells only).
3. Typed API client for `POST /api/v1/calculate`, with network/HTTP error handling and mapping
   of backend `{"error": "..."}` messages.
4. Client-side validation (valid number, single operand for square root) and error state.
5. Dev proxy to the backend (`/api` → `localhost:8080`) or `VITE_API_URL`.
6. Tests: hook/logic and API client (mocked fetch).
7. Verify: `npm run lint`, `npm run build`, `npm test -- --coverage`.
8. **Ask for human validation.**

### Step 5 — Frontend: creative calculator interface (UI only)
Goal: a creative, calculator-like interface with clickable buttons, built on top of the Step 4 foundation.

1. Components: `Calculator` (container), `Display` (current value + expression history line),
   `Keypad`, `Button` (variants: digit, operator, action, equals).
2. Buttons (click-based, simulating a physical calculator):
   - Digits `0–9` and decimal point `.`
   - Operations `+`, `−`, `×`, `÷`
   - Optional operations `xʸ` (power), `√` (square root), `%` (percentage)
   - Actions `C` (clear), `⌫` (backspace), `±` (toggle sign), `=` (equals)
3. Behavior: a small state machine in `useCalculator` (entering first operand → operator →
   second operand → result); unary operations (`√`, `%`) are sent immediately; `=` calls the API;
   chained operations use the previous result; the display shows loading and error states.
4. Creative design:
   - Distinct colors per button type, light/dark theme toggle, rounded "device" body with soft shadows.
   - Pressed-state animation, hover/focus states, subtle result transition.
   - Expression line above the main display (e.g. `12 × 3 =`).
   - Responsive grid (mobile-first); touch-friendly button sizes (≥ 44px).
5. Accessibility: real `<button>` elements with `aria-label` (e.g. "divide"), visible focus,
   `aria-live="polite"` for result/error, optional keyboard support (digits, operators, Enter, Backspace, Escape).
6. Tests: component tests for the main flows (click `7 × 6 =` → `42`), error flow (`1 ÷ 0`),
   clear/backspace, and keyboard input (API mocked).
7. Verify: `npm run lint`, `npm run build`, `npm test -- --coverage`; check the layout in the browser
   at desktop and mobile widths.
8. **Ask for human validation**

### Step 6 — Integration
1. Start backend and frontend; test the flow end to end (curl + browser).
2. Adjust CORS/proxy; validate error cases in the UI.
3. Confirm that each UI action produces the expected request/response entries in the backend logs
   and console (Step 3).
4. **Ask for human validation.**

### Step 7 — Docker (optional)
1. `backend/Dockerfile` multi-stage (Go build → distroless/alpine image).
2. `frontend/Dockerfile` multi-stage (build → nginx serving static files and proxying `/api`).
3. `docker-compose.yml` with both services; validate with `docker compose up --build` and `curl`.
4. **Ask for human validation.**

### Step 8 — Documentation
README with: overview, prerequisites, setup, how to run (local and Docker), how to run
tests/coverage, API examples (success and error `curl` calls), observability (log format and
console equivalents), and design decisions (domain/HTTP separation, stdlib, typed errors,
float64 limitations, single POST vs. per-operation endpoints, UI state machine).
**Ask for human validation.**

### Step 9 — Final review (checklist)
- [ ] All tests pass; coverage reported for both layers
- [ ] Lint/vet/build without errors
- [ ] Every JSON response is logged, with its console equivalent
- [ ] README complete and API examples tested
- [ ] PROMPTS.md filled in
- [ ] Docker working (if done)
- [ ] Repository published and link shared
- [ ] **Final human validation before publishing**

## Out of Scope
Authentication, database, calculation history, i18n, complex CI.
