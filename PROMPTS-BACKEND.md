# PROMPTS-BACKEND.md — Backend prompt script (skill `/go-expert`)

Step-by-step script to build the calculator backend **without writing code manually**: each prompt below must be pasted into the agent, **one at a time, in order**. Sources: [doc.md](./doc.md) (challenge), [instructions.md](./instructions.md) (execution plan) and [.github/skills/go-expert-skill/SKILL.md](./.github/skills/go-expert-skill/SKILL.md) (mandatory standards).

## Environment status (already verified)

| Item | Status |
|------|--------|
| Go | `go1.27.5 windows/amd64`, installed at `%LOCALAPPDATA%\go-sdk\go\bin` and added to the user PATH (**open a new terminal** to pick it up) |
| Node / npm | `v26.15.1` / `11.21.3` |
| Backend (boilerplate) | `calculator-backend/` — `go.mod` (module `github.com/thauan01/calculator/calculator-backend`) + `cmd/server/main.go` (only prints a message). `go build` and `go vet` pass |
| Frontend (boilerplate) | `calculator-frontend/` — Vite + React 19 + TS. `npm run build` and `npm run lint` pass (no Vitest yet, it is part of the frontend plan) |

> **Discrepancy to note:** `instructions.md` mentions `/backend` and `/frontend`; the actual folders are `calculator-backend` and `calculator-frontend`. The prompts below use the real names.

## How to use

1. Each prompt follows the structure `Context / Task / Behavior to preserve / Definition of done` and starts by invoking the skill (`/go-expert`) so the agent applies SOLID, size limits, tooling gates, etc.
2. Every step ends with a **HUMAN VALIDATION GATE**: the agent must stop, summarize and ask for your approval (`ask_user`). Only move forward once you approve.
3. The "Evaluator checklist" of each step is for **you** (the human) to check before approving.
4. Record each prompt actually used in `PROMPTS.md` (challenge deliverable) — Prompt 0 already sets this up.

## Decisions that need your approval (read before Prompt 1)

The `go-expert` skill and `instructions.md` conflict on a few points. Proposed resolution (change it here if you disagree; the prompts already follow this proposal):

| Topic | `go-expert` skill | `instructions.md` | Adopted proposal |
|-------|-------------------|-------------------|------------------|
| Dependencies | external libs (Prometheus, OTel) | stdlib only | **Stdlib only** (the challenge asks for simplicity) |
| `/metrics` and OpenTelemetry | mandatory | not mentioned ("no extra features") | **Out of scope**; document in the README as a conscious decision |
| `/readyz` | mandatory | only `/healthz` | **Include** `/readyz` (near-zero cost, no database) |
| Structure | by domain, `Application` struct, `main()` < 20 lines | `cmd/server`, `internal/calculator`, `internal/http`, `internal/observability` | **Combine**: instructions structure + the skill's `Application` struct/short `main()` |
| Lint/vuln | `golangci-lint`, `govulncheck` | `go vet`, `go test -race -cover` | **Use all** (install via `go install`) |
| Correlation | `traceId` | `X-Request-ID` | **`request_id`** (accept `X-Request-ID`); no distributed tracing |

---

## Prompt 0 — Preparation and context

```
/go-expert

Context:
We are building the backend (Go) of the full-stack calculator described in doc.md, following the plan in instructions.md
and the standards of the go-expert skill (.github/skills/go-expert-skill/SKILL.md).
Fixed assumptions: folder calculator-backend (not /backend), module github.com/thauan01/calculator/calculator-backend,
standard library only, Windows/PowerShell. Known conflicts between the skill and instructions.md:
stdlib vs Prometheus/OTel, /readyz, folder structure, traceId vs request_id.

Task:
Read doc.md, instructions.md and SKILL.md in full and answer:
1. A summary (max. 10 lines) of what the backend needs to deliver.
2. The points where the skill and instructions.md conflict and how you propose to resolve them.
3. The final tree of folders and files you intend to create in calculator-backend/, with 1 line of responsibility per file.
Create the file PROMPTS.md at the root (if it does not exist) and start recording in it every prompt I send.

Behavior to preserve:
Do not write code or change any existing file; the only file that may be created is PROMPTS.md.
Do not propose external dependencies. Do not move on to the next step without my approval.

Definition of done:
Summary, list of conflicts with proposed resolution and file tree presented; PROMPTS.md created;
the agent stopped and asked for my validation via ask_user.
```

**Evaluator checklist:** does the tree respect "domain separated from HTTP"? Was no external dependency proposed? Did the agent stop and ask?

---

## Prompt 1 — Environment check and quality tooling

```
/go-expert

Context:
Backend step 1. calculator-backend contains only the boilerplate (go.mod + cmd/server/main.go that prints a message).
Go 1.27.5 is already installed and on the PATH. The go-expert skill requires these gates: gofmt, go vet, golangci-lint, go test -race, govulncheck.
No business code exists yet.

Task:
1. Confirm `go version`, `go env GOPATH GOFLAGS` and that `go build ./...` and `go vet ./...` pass in calculator-backend.
2. Check whether golangci-lint and govulncheck are installed; if not, install them via `go install`
   (golangci-lint at the latest stable version compatible with my Go; govulncheck@latest) and confirm they are on the PATH.
3. Create .golangci.yml in calculator-backend per the skill (errcheck, govet, staticcheck, ineffassign, unused, gofmt, goimports,
   misspell, unconvert, unparam, gosec, bodyclose, noctx), adjusting linters that were renamed/removed in the installed version
   (e.g.: gosimple merged into staticcheck) and explaining each adjustment.
4. Create a Makefile OR scripts/check.ps1 (whichever works on Windows; justify) with the targets: lint (gofmt -l, go vet, golangci-lint),
   test (-race -coverprofile=coverage.out + go tool cover -func), build and check (lint + test + govulncheck).
5. Confirm that the root .gitignore covers binaries, coverage.out, node_modules and dist.
6. Run the `check` target and show the output.

Behavior to preserve:
Do not create business code. Do not change the existing go.mod or main.go. Do not hide failures: if `-race` fails due to a missing
CGO/C compiler on Windows, say so clearly and propose an alternative. Record the prompt in PROMPTS.md.

Definition of done:
`golangci-lint --version` and `govulncheck -version` respond; .golangci.yml and the checks script exist; the `check` target runs
(green, or with the -race limitation explicitly documented); .gitignore checks out; the agent asked for my validation via ask_user.
```

**Evaluator checklist:** do `golangci-lint --version` and `govulncheck -version` respond? Does `check` run without errors? If `-race` did not work, is the explanation honest?

---

## Prompt 2 — Domain: errors and pure operations

```
/go-expert

Context:
Backend step 2.1: domain layer in calculator-backend/internal/calculator, stdlib only. The tooling from Prompt 1
(golangci-lint, checks script) already exists. The domain will later be consumed by the HTTP layer and must not know about HTTP.
Operations required by the challenge: add, subtract, multiply, divide; optional: power, sqrt, percentage.

Task:
Write TESTS FIRST (table-driven, t.Run) and then the minimal implementation to make them pass:
- Pure functions (float64 -> (float64, error)): Add, Subtract, Multiply, Divide, Power, Sqrt, Percentage.
- errors.go with exported sentinels: ErrDivisionByZero, ErrNegativeSqrt, ErrInvalidInput (and ErrOverflow if it makes sense);
  use errors.Is/%w; messages in lowercase and without PII.
- NaN/±Inf input or result becomes an error, it is never returned.
- Define Percentage (e.g.: a% of b), document it in a short comment and tell me which one you chose.
- Power: handle 0^negative, negative base with fractional exponent (NaN) and overflow. Divide: divisor 0 (including -0) => ErrDivisionByZero.
- `Operation` type (string) with constants and a registry/map of operations to resolve by name WITHOUT a giant switch
  (Strategy/Open-Closed), distinguishing unary (sqrt) from binary operations.
- Small `Service` facade with a Calculate method that validates arity (sqrt does not require b; binary operations require a and b)
  and returns ErrInvalidInput/ErrUnknownOperation.
- One concept per file (errors.go, operations.go, service.go), functions < 50 lines.
Required cases: 0.1+0.2 (tolerance), negatives, zero, MaxFloat64*2, 1/0, 0/0, sqrt(-1), sqrt(0), 0^-1, (-8)^(1/3),
NaN/Inf as input, unknown operation, wrong arity.

Behavior to preserve:
No import of net/http or any external package in the domain. Do not create handlers, middlewares or a new main.
Do not use //nolint. Record the prompt in PROMPTS.md.

Definition of done:
`gofmt -l .` with no output; `go vet ./...` and `golangci-lint run` clean; `go test ./... -race -cover` green with coverage >= 95% in
internal/calculator; all required cases covered; the definition of Percentage was explained; the agent asked for my validation via ask_user.
```

**Evaluator checklist:** does the package not import `net/http`? Is there an error for every edge case? Did the agent explain the percentage definition and `float64` precision? Package coverage ≥ 95%?

---

## Prompt 3 — HTTP API: contract, handler and validation

```
/go-expert

Context:
Backend step 2.2: HTTP layer in calculator-backend/internal/http, stdlib only (net/http, Go 1.22+ routing).
The domain (internal/calculator, with Service and sentinel errors) is already validated. Log/CORS/recover middlewares come in the next prompts.

Task:
TESTS FIRST with httptest (table-driven), then the implementation of the contract:
- POST /api/v1/calculate with {"operation":"add","a":1,"b":2} => 200 {"result":3}.
- Errors always as JSON {"error":"message"}; Content-Type: application/json on ALL responses.
- 400: malformed JSON, unknown fields (DisallowUnknownFields), missing required field (distinguish "a":0 from missing "a" via pointers),
  unknown operation and domain errors (division by zero, negative root, invalid input).
- 405 (with Allow header) and 404 also as JSON; 413 above the limit (http.MaxBytesReader, tell me the chosen value, e.g.: 1 MB);
  415 if Content-Type is not application/json; reject a body with more than one JSON.
- Map domain error -> HTTP status in ONE single place (errors.Is), without leaking internal errors; unexpected => generic 500.
- GET /healthz => 200 {"status":"healthy"} and GET /readyz => 200 {"status":"ready"}.
Design: the handler depends on a small interface (Calculator, 1 method) defined in the http package (DIP/ISP); NewServer/NewRouter constructor
with functional options; writeJSON/writeError and DTOs in files separate from the domain; composable router with type
Middleware func(http.Handler) http.Handler and a Chain function. Test with a fake of the interface and with the real Service in a light integration test.

Behavior to preserve:
The domain must not be changed nor start importing net/http. Do not create log, CORS or recover middlewares yet.
Stdlib only; files < 300 lines, functions < 50 lines; comments only where necessary. Record the prompt in PROMPTS.md.

Definition of done:
`gofmt -l .`, `go vet ./...` and `golangci-lint run` clean; `go test ./... -race -cover` green; each status of the contract
(200/400/404/405/413/415/500) has at least one test; `{"a":0}` is accepted and `{}` is rejected; 404/405 are returned as JSON;
the agent asked for my validation via ask_user.
```

**Evaluator checklist:** can I read the contract and find each status code tested? Is `{"a":0}` accepted and `{}` rejected? Do 404/405 come as JSON?

---

## Prompt 4 — Middlewares: recover and CORS

```
/go-expert

Context:
Backend step 2.3. The HTTP API already meets the contract and defines the Middleware type and the Chain function (Prompt 3).
The frontend (Vite, another origin) will need to call the API, so CORS is required. Observability (Prompts 7–8) will plug logs into recover later.

Task:
Tests first, then two middlewares in separate files (in internal/http/middleware or in the http package; justify the choice), stdlib only:
1. Recover: catches panic and responds 500 {"error":"internal server error"} without leaking details; exposes an extension point
   (injected callback/logger) so the panic log with stack trace can be wired up later.
2. CORS configurable via CORS_ALLOWED_ORIGINS (comma-separated list; "*" allowed; empty = blocks cross-origin).
   Preflight OPTIONS => 204 with Allow-Methods/Allow-Headers (Content-Type, X-Request-ID) and Vary: Origin.
   A disallowed origin does not receive CORS headers.
Each middleware: constructor with options and a single responsibility.
Tests: panic => 500 JSON; allowed / disallowed / wildcard origin; preflight; absence of Origin header.

Behavior to preserve:
The contract and the tests from Prompt 3 keep passing without changes. The 500 body never contains the panic message.
No external dependencies, no //nolint. Record the prompt in PROMPTS.md.

Definition of done:
`gofmt -l .`, `go vet ./...` and `golangci-lint run` clean; `go test ./... -race -cover` green; all listed test scenarios covered;
preflight does not fall into 405; the agent asked for my validation via ask_user.
```

**Evaluator checklist:** does the 500 body not contain the panic message? Does the preflight not require authentication nor fall into 405?

---

## Prompt 5 — Configuration, `Application` and graceful shutdown

```
/go-expert

Context:
Backend step 2.4. Domain, HTTP API, recover and CORS already exist. What is missing is the bootstrap required by the go-expert skill:
Application struct with NewApplication()/Run()/Shutdown(), main() with fewer than 20 lines and graceful shutdown with a configurable timeout.
Stdlib only. Configuration comes from environment variables.

Task:
1. internal/config: Config struct loaded from the environment with defaults and validation (errors with %w):
   PORT (8080), CORS_ALLOWED_ORIGINS, LOG_LEVEL (info), LOG_CONSOLE (true), SHUTDOWN_TIMEOUT (e.g.: 10s), SERVICE_VERSION (dev),
   and http.Server timeouts (ReadHeaderTimeout, ReadTimeout, WriteTimeout, IdleTimeout; gosec requires ReadHeaderTimeout).
   Tests: defaults, valid values, invalid values (PORT="abc", LOG_LEVEL="x").
2. Application (in cmd/server or internal/app; justify): NewApplication() wires dependencies in order; Run() starts the server and blocks until
   SIGINT/SIGTERM (signal.NotifyContext) or an error; Shutdown(ctx) stops with a configurable timeout (defer cancel).
3. main() with FEWER than 20 lines, calling NewApplication/Run and exiting with os.Exit(1) on error; no os.Exit outside main.
4. Initialization errors wrapped with context (%w) and propagated up to main.
5. Run/Shutdown test: injectable listener on an ephemeral port, request to /healthz, cancel the context and verify that Run returns without error within the timeout.
6. Manual verification: `go run ./cmd/server`, `curl.exe -i http://localhost:8080/healthz` and Ctrl+C.

Behavior to preserve:
The tests and the contract from previous prompts stay green. The default port stays 8080. No os.Exit/panic outside main,
no //nolint for complexity, no external dependencies. Record the prompt in PROMPTS.md.

Definition of done:
`gofmt -l .`, `go vet ./...` and `golangci-lint run` clean; `go test ./... -race -cover` green; `main()` with < 20 lines;
Ctrl+C ends with a clean shutdown (show the output); the server uses ReadHeaderTimeout; the agent asked for my validation via ask_user.
```

**Evaluator checklist:** does `main()` have < 20 lines? Does Ctrl+C end with a clean message? Does `ReadHeaderTimeout` exist?

---

## Prompt 6 — Milestone: full API verification (Step 2 of instructions)

```
/go-expert

Context:
Closing Step 2 of the backend (domain, API, recover/CORS, config and Application ready). Before adding observability,
we need independent verification that everything really works, and a review against the go-expert skill's "New Service Checklist".
Conscious decisions already approved: /metrics, OpenTelemetry and traceId are out of scope.

Task:
1. Run the full gate: gofmt -l . (no output), go vet ./..., golangci-lint run, go test ./... -race -coverprofile=coverage.out,
   go tool cover -func=coverage.out, govulncheck ./...
2. Start the server and run with curl.exe a table of real calls (command, status and body): add, subtract, multiply, divide, power,
   sqrt, percentage; division by zero; sqrt of a negative; invalid JSON; unknown field; unknown operation; GET on
   /api/v1/calculate; nonexistent route; huge body; wrong Content-Type; preflight OPTIONS with Origin.
3. Review your own code against the "New Service Checklist": what was met, what was deferred (and why) and technical debt.
4. Report coverage per package and point out gaps.

Behavior to preserve:
Do not add features or refactor unnecessarily; only fix what the verification shows broken, and report each fix.
Do not reduce tests or loosen linters to pass the gates. Record the prompt in PROMPTS.md.

Definition of done:
All gates green with the output shown; table of real curls covering the entire contract (200/400/404/405/413/415 and preflight);
skill checklist filled in with justifications; total coverage >= 85% with gaps listed;
the agent asked for my validation via ask_user.
```

**Evaluator checklist:** does the curl table cover all contract errors? Are the exceptions to the skill justified? Is total coverage acceptable (≥ 85%)?

---

## Prompt 7 — Observability: structured logger + console mirror

```
/go-expert

Context:
Backend step 3.1 (observability). Requirement: EVERY JSON response of the API must be published to the logs, with an equivalent log on the console.
The API and the bootstrap already exist and Config already has LOG_LEVEL and LOG_CONSOLE. Stdlib only (log/slog). This prompt only creates the logging package;
the integration with HTTP is the next prompt.

Task:
In calculator-backend/internal/observability, tests first:
1. Structured logger with slog.JSONHandler (UTC ISO-8601 timestamp, uppercase level, service{name,version,environment} per the skill, msg).
2. Second handler (fan-out/Composite/Decorator) that, for EACH structured record, automatically prints the readable line to stdout;
   no log call may exist in only one of the outputs. EXACT formats:
   [INFO] server started on :8080 | [REQ] <id> POST /api/v1/calculate <body> | [RES] <id> 200 3ms <json> |
   [ERR] <id> 400 1ms <json> | [PANIC] <id> <message> | [INFO] server shutting down (signal: interrupt)
3. LOG_LEVEL (debug|info|warn|error) controls the level; LOG_CONSOLE (default true) turns only the console mirror on/off.
4. Redaction layer: never log Authorization, Cookie or sensitive headers; redaction function tested;
   explain why it exists even without PII in this domain.
5. Truncate logged bodies at 4 KB with an explicit marker (e.g.: "...[truncated N bytes]"), without breaking UTF-8 or the log's JSON.
6. Small Logger interface so middlewares depend on an abstraction.
Tests with a buffer: each structured entry produces the console line; exact format of each line; LOG_CONSOLE=false removes only the console;
levels; truncation; redaction.

Behavior to preserve:
Do not integrate with HTTP yet and do not change the behavior of the existing API, domain or config. Stdlib only; no //nolint;
functions < 50 lines, files < 300 lines. Record the prompt in PROMPTS.md.

Definition of done:
`gofmt -l .`, `go vet ./...` and `golangci-lint run` clean; `go test ./... -race -cover` green; there is a single point in the code that guarantees
"every structured entry has a console mirror"; the line formats match the table in instructions.md (Step 3);
the agent asked for my validation via ask_user.
```

**Evaluator checklist:** is there a single point that guarantees "every entry has a mirror"? Do the line formats match the table in `instructions.md` (Step 3)?

---

## Prompt 8 — Response log middleware and Request ID

```
/go-expert

Context:
Backend step 3.2. The internal/observability package (JSON logger + console mirror) already exists, as do the Recover and CORS middlewares
and the Application. What is missing is wiring everything to HTTP so that every JSON response is logged, with correlation by request_id. Stdlib only.

Task:
Tests first (httptest + log buffer), then:
1. RequestID middleware: uses the received X-Request-ID (validate maximum length and safe characters, against log injection) or generates a new one
   (crypto/rand, hex); stores it in the context.Context and ALWAYS returns it in the X-Request-ID response header.
2. http.ResponseWriter wrapper that captures status (default 200), bytes and the COMPLETE response BODY (bounded buffer),
   preserving http.Flusher/Unwrap where applicable, without changing what is sent to the client.
3. Logging middleware: logs the request (request_id, method, path, body limited to 4 KB, reading and RESTORING the body)
   and the response (request_id, status, latency_ms, response = complete JSON as returned); INFO for 2xx/3xx, WARN for 4xx,
   ERROR for 5xx, with the error field extracted from the error JSON.
4. Integrate Recover with the logger: panic => level=ERROR with panic and stack trace (runtime/debug.Stack) and a [PANIC] line on the console;
   the client still receives a generic 500 JSON with X-Request-ID.
5. Chain: RequestID -> Logging -> Recover -> CORS -> router; explain and test why Recover sits inside Logging
   (so the panic's 500 response is also logged).
6. Application emits "server started" (port, version) and "server shutting down" (signal).
Required tests: logged body byte-for-byte identical to the returned one; console line for each structured entry; request_id equal
across request log, response log and header; incoming X-Request-ID respected and a malicious one (with a line break) replaced;
truncation; 400/404/405/413/500 at the right level; panic; health checks (decide and document; suggestion: log at DEBUG).
Manual verification with curl.exe (success and error) showing the JSON log and the console line side by side.

Behavior to preserve:
The API contract (status, bodies, existing headers) and all previous tests remain unchanged; the body sent to the client does not change
because of logging. No sensitive headers in the logs. No external dependencies, no //nolint. Record the prompt in PROMPTS.md.

Definition of done:
`gofmt -l .`, `go vet ./...`, `golangci-lint run`, `go test ./... -race -cover` and `govulncheck ./...` clean/green; all required tests pass;
the manual demonstration shows [REQ]/[RES]/[ERR] with the same request_id and the complete JSON; the agent asked for my validation via ask_user.
```

**Evaluator checklist:** does the `[RES]` log contain the complete JSON? Is an `X-Request-ID` with `\n` rejected? Does the panic's 500 appear in the logs?

---

## Prompt 9 — Final backend review (hardening)

```
/go-expert

Context:
Backend functionally complete (domain, API, recover/CORS, config/Application, observability). Before moving on to documentation,
it needs an adversarial review against the anti-patterns and the "New Service Checklist" of the go-expert skill.

Task:
Review calculator-backend and fix what you find:
1. Skill anti-patterns: functions > 50 lines, files > 300 lines with multiple responsibilities, complexity //nolint, errors without %w,
   os.Exit outside main, ignored context, organization by technical layer instead of by domain.
2. Security: body limits and timeouts, log injection, leaking internal errors, X-Content-Type-Options: nosniff, gosec clean.
3. Concurrency: leaking goroutines, shared state without mutex, `go test -race -count=3`.
4. Tests: duplicated cases, brittle tests (dependent on time or a fixed port), coverage gaps; generate coverage.out and coverage.html (ignored in git).
5. Full gate: gofmt, vet, golangci-lint, test -race -cover, govulncheck and `go build -o bin/server ./cmd/server`.
6. Start the binary and confirm GET /healthz, POST /api/v1/calculate (success and error) and the logs as specified.
Deliver: list of findings (severity, file, fix applied), gate outputs and final coverage per package.

Behavior to preserve:
Do not add features. The API contract, the log format and the existing tests remain valid; any behavior change
must be explicitly reported. Do not suppress findings with //nolint nor loosen the linter configuration. Record the prompt in PROMPTS.md.

Definition of done:
All gates green and reproducible by me with the same checks script; no complexity //nolint; findings report delivered;
compiled binary responds as expected; final coverage reported; the agent asked for my final backend validation via ask_user.
```

**Evaluator checklist:** no complexity `//nolint`? Gates green and reproducible by me?

---

## Prompt 10 — Backend documentation (input for the README)

```
/go-expert

Context:
Step 8 (backend part). The backend is validated. The challenge requires a README with setup, how to run,
API call examples and design decisions. The frontend (calculator-frontend) will write its own section.

Task:
Write the backend section of README.md at the root (create the README if it does not exist) with:
prerequisites (Go version); setup; how to run (go run and binary); environment variables (table with defaults);
how to run tests/lint/coverage; API reference (each endpoint with REAL curl.exe examples of success and error, all executed by you,
with the true output); log format (example JSON and the equivalent console line for each event); folder structure;
design decisions: domain/HTTP separation, stdlib only, sentinel errors, float64 limitations, single POST vs. one endpoint per operation,
middleware order and why /metrics and OpenTelemetry were left out of scope.

Behavior to preserve:
Do not delete or rewrite existing README content (for example, the frontend section). Do not change code. Do not invent behavior:
every claim must be verified in the code or in a real run. Record the prompt in PROMPTS.md.

Definition of done:
Backend section complete in the README; all curl examples were executed and the pasted outputs are real; all listed environment variables
exist in the code; the test/lint/coverage commands in the README work as described; the agent asked for my validation via ask_user.
```

**Evaluator checklist:** copy and run 3 examples from the README — do the outputs match? Do the listed environment variables exist in the code?

---

## Summary order and mapping to instructions.md

| Prompt | Deliverable | Step in instructions.md |
|--------|-------------|-------------------------|
| 0 | Context, plan, `PROMPTS.md` | 1 |
| 1 | Environment + lint/vuln + checks script | 1 / 2.6 |
| 2 | Domain (errors + operations) | 2.2 |
| 3 | HTTP API (contract + validation) | 2.3 |
| 4 | Recover + CORS | 2.3 |
| 5 | Config + `Application` + shutdown | 2.4 |
| 6 | Step 2 verification | 2.5–2.6 |
| 7 | Structured logger + console mirror | 3.1–3.7 |
| 8 | Response middleware + Request ID | 3.2–3.4, 3.8–3.9 |
| 9 | Hardening and final review | 9 |
| 10 | Backend README | 8 |

## Backend acceptance criteria (for you, the evaluator)

- [ ] `go build`, `gofmt -l .`, `go vet`, `golangci-lint run`, `go test -race -cover`, `govulncheck` pass
- [ ] `main()` < 20 lines; domain without `net/http`; stdlib only
- [ ] All contract errors (400/404/405/413/415/500) as JSON `{"error":...}`
- [ ] Each response generates a complete JSON log **and** an equivalent console line, with consistent `request_id`
- [ ] Graceful shutdown confirmed with Ctrl+C
- [ ] `PROMPTS.md` contains all prompts used
- [ ] README (backend section) verified by running its examples
