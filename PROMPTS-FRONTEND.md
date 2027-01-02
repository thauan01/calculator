# PROMPTS-FRONTEND.md - Frontend prompt roadmap (skill `/frontend-developer`)

Step-by-step roadmap to build the calculator frontend **without writing code manually**:
each prompt below must be pasted into the agent, one at a time and in order. Sources:
[doc.md](./doc.md), [instructions.md](./instructions.md),
[PROMPTS-BACKEND.md](./PROMPTS-BACKEND.md) and
[.github/skills/frontend-developer-skill/SKILL.md](./.github/skills/frontend-developer-skill/SKILL.md).

## Environment state

| Item | State |
|------|-------|
| Frontend | `calculator-frontend/` - Vite + React 19.3.1 + TypeScript 7.1.2 |
| Backend | `calculator-backend/` implemented and validated in earlier steps |
| API | `POST http://localhost:8080/api/v1/calculate`, `GET /healthz` and `GET /readyz` |
| Intended proxy | `/api` -> `http://localhost:8080` in Vite |
| Current styling | default Vite scaffold; the calculator does not exist yet |
| Current frontend tests | Vitest and Testing Library are not installed yet |
| Node / npm | `26.15.1` / `11.21.3` |

The actual folder names are `calculator-backend` and `calculator-frontend`. Do not use `/backend`
or `/frontend` as absolute paths.

## How to use

1. Use `/frontend-developer` in every frontend implementation or review prompt.
2. Each prompt follows `Context / Task / Behavior to preserve / Definition of done`.
3. Every step ends with a **HUMAN VALIDATION GATE**: the agent must summarize the work,
   show the changed files and the command results, and stop with `ask_user`.
4. Do not move forward until the user approves the gate.
5. Record each prompt actually used in `PROMPTS.md`, without deleting existing records.
6. Do not mix steps: the goal is to deliver small, verifiable changes.

## Contract between frontend and backend

- Development base URL: `/api` proxy to `http://localhost:8080`.
- Configurable alternative: `VITE_API_URL`.
- Request:
  `POST /api/v1/calculate`
  `Content-Type: application/json`
  `{"operation":"add","a":1,"b":2}`
- Operations: `add`, `subtract`, `multiply`, `divide`, `power`, `sqrt`, `percentage`.
- Percentage: `a percent of b`, that is, `a * b / 100`.
- Success: `200 {"result":3}`.
- Error: `400 {"error":"division by zero"}` and the other errors documented by the backend.
- `sqrt` requires only `a`; the other binary operations require `a` and `b`.

---

## Prompt 0 - Frontend preparation and context

```
/frontend-developer

Context:
We are building the React + TypeScript frontend of the full-stack calculator described in doc.md and
instructions.md. The real frontend lives in calculator-frontend/. The real backend lives in
calculator-backend/ and already implements POST /api/v1/calculate, /healthz and /readyz.

Read in full: doc.md, instructions.md, PROMPTS-BACKEND.md,
.github/skills/frontend-developer-skill/SKILL.md and the current README.md.

Task:
1. Summarize in at most 10 lines what the frontend needs to deliver.
2. Confirm Node/npm, React, React DOM, TypeScript, Vite and oxlint.
3. Inspect src/ and list what will be replaced or removed from the Vite scaffold.
4. Present the planned final tree for calculator-frontend/, with one line of responsibility per file.
5. Confirm that PROMPTS.md exists at the root and add only one record indicating that the frontend
   prompt roadmap is being started.

Behavior to preserve:
Do not write business code. Do not change App.tsx, App.css, index.css, package.json or vite.config.ts.
The only change allowed in this step is PROMPTS.md. No external dependencies yet.

Definition of done:
Summary, confirmed versions, scaffold inventory and final tree presented;
PROMPTS.md updated with the milestone for this prompt; the agent stopped and asked for my approval via ask_user.
```

**Evaluator checklist:** does the tree separate API, types, hook, components and tests? Was no code changed?

---

## Prompt 1 - Test tooling and scripts

```
/frontend-developer

Context:
Frontend step 4. Prompt 0 confirmed the initial state and the frontend is still just the scaffold.
The goal of this step is to prepare React Testing Library, Vitest and a reproducible quality gate,
without implementing the calculator yet.

Task:
1. Install as development dependencies:
   vitest, jsdom, @testing-library/react, @testing-library/jest-dom and @testing-library/user-event.
   Use @vitest/coverage-v8 if needed for the coverage report.
2. Configure Vitest in Vite (jsdom test environment, setupFiles and coverage).
3. Add package.json scripts: test, test:coverage and possibly check.
4. Create a test setup with jest-dom.
5. Create a minimal initial test proving that Vitest + React Testing Library render a component.
6. Update PROMPTS.md with this prompt.

Behavior to preserve:
Do not implement calculator components. Preserve npm run dev, npm run build and npm run lint.
Do not use unnecessary global mocks or coverage thresholds yet.
Keep the lockfile consistent.

Definition of done:
npm run lint passes; npm run build passes; npm test -- --run passes;
npm run test:coverage generates project coverage; package installed with no new manifest vulnerability
that is addressable in this scope; the agent asked for my approval via ask_user.
```

**Evaluator checklist:** were Vitest and Testing Library installed via npm? Do the scripts work in PowerShell?
Does the initial test pass without real backend instances?

---

## Prompt 2 - Typed API contract

```
/frontend-developer

Context:
Frontend step 4.1. Vitest and Testing Library already exist. Before the interface, create a typed and
testable API layer in calculator-frontend/src/api/. Do not call the API directly from components.

Task:
Write tests first for:
1. A request for add with POST, Content-Type application/json and the correct JSON body.
2. A 200 response with {"result":3} converted to the expected type.
3. A 400 response with {"error":"division by zero"} converted into a friendly domain error.
4. A non-JSON HTTP response or an error without payload converted into a safe generic error.
5. Network failure converted into a clear message, without leaking internal details.
6. Request abort/cancellation, if implemented in the client.
7. Base URL: /api in development and VITE_API_URL when configured.

Minimal implementation:
- Types for Operation, CalculateRequest, CalculateSuccess, CalculateError and CalculatorError.
- Client with native fetch (no axios); POST /api/v1/calculate.
- Timeout or AbortController to avoid indefinitely pending requests.
- Safe response parsing, checking status and expected format.
- Client tests with mocked fetch, no external dependencies for HTTP, next to the code (*.test.ts).
- Single-responsibility files in src/api/ and src/types/.
- Configure the proxy in vite.config.ts: /api -> http://localhost:8080.
- Optionally create .env.example with VITE_API_URL=/api.

Behavior to preserve:
The frontend must not implement calculations on the client; the backend remains the source of the result.
Errors shown to the user must be readable and must not leak HTML, stack traces or the raw response.
Do not add persistent history, authentication or a fake backend.
Update PROMPTS.md with this prompt.

Definition of done:
npm run lint, npm run build and npm run test:coverage green;
tests cover 200, 400, invalid response, network error and timeout/cancellation;
no UI component implemented in this step;
the agent asked for my approval via ask_user.
```

**Evaluator checklist:** is the JSON body sent correct? Are 400 errors separated from network failures?
Does the URL use /api locally and allow VITE_API_URL?

---

## Prompt 3.1 - Pure calculator reducer

```
/frontend-developer

Context:
Frontend step 4.2. The typed API client is approved. Create only the pure reducer (no React, no fetch,
no components and no CSS) in src/hooks/calculatorReducer.ts, with types in src/types/. The hook that connects
the reducer to the API client will be Prompt 3.2.

Task:
Model a reducer/state machine with states:
- first operand input
- operator selected
- second operand input
- result
- error
- loading during request

Define actions for:
- digit, decimal, toggle-sign, backspace, clear
- select-operation, evaluate, unary-operation
- calculate-request, calculate-success, calculate-error

Required behavior:
- Digits 0-9 and decimal point.
- Operations +, -, *, / (visually presented as +, −, ×, ÷).
- Optional operations power, sqrt and percentage.
- C clears everything; backspace removes the last character; ± toggles the sign.
- Unary sqrt/% mark the state as ready to be sent immediately to the backend.
- = marks the state as ready to be sent to the backend for binary operations.
- Chained operations use the previous result as the first operand.
- Business rule in the backend: division by zero, sqrt of a negative and any other domain rule
  are decided only by the backend; the reducer only stores the error message received.
- The display value does not accept NaN/Infinity.
- Local validation only of the input format: empty number, isolated dot, excessive exponent and -0.

Table-driven tests (pure reducer, no network mocks):
- 7 × 6 = -> state ready to send {operation:"multiply",a:7,b:6}; calculate-success with 42 updates result and expression.
- calculate-error with "division by zero" -> error state with the backend message.
- sqrt(-1) is always sent to the backend; the frontend does not reject it locally.
- 50 % 200 in the UI format: 50% of 200, sends {operation:"percentage",a:50,b:200}.
- backspace, clear, toggle sign, repeated decimal, chained 7 + 2 × 3.
- digit/operation/evaluate actions are ignored during loading.
- recovering from an error allows new input.

Behavior to preserve:
The reducer and functions are pure, with no side effects; do not duplicate logic in components.
Do not do arithmetic calculation in the frontend, except parsing, formatting and state machine transitions.
Tests live next to the code (calculatorReducer.test.ts), not in a separate folder.
Update PROMPTS.md with this prompt.

Definition of done:
npm run lint, npm run build and npm run test:coverage green;
reducer coverage >= 85%;
all main flows and loading/error states covered;
the definition of percentage and the rule "business decisions in the backend" (incl. negative sqrt) are
explained in the code or README;
the agent asked for my approval via ask_user.
```

**Evaluator checklist:** is the reducer pure? Is there no calculation or domain rule duplicating the API?
Does the machine ignore input during loading and support chained operations?

---

## Prompt 3.2 - useCalculator hook integrated with the API client

```
/frontend-developer

Context:
Frontend step 4.3. The pure reducer (Prompt 3.1) and the typed API client (Prompt 2) are approved.
Create the useCalculator hook in src/hooks/useCalculator.ts, without importing components or CSS.

Task:
1. Use useReducer with the reducer from Prompt 3.1.
2. Receive the API client by injection (parameter with a default for the real client); do not use fetch directly.
3. When the state indicates a send, dispatch calculate-request, call the client and dispatch
   calculate-success or calculate-error.
4. Expose state and actions (digit, decimal, toggleSign, backspace, clear, selectOperation, evaluate,
   unaryOperation) to the components.
5. Cancel the pending request on unmount (AbortController) and do not update state after unmount.
6. Ensure loading never gets stuck on timeout, abort or network error.

Tests (renderHook + mocked API client):
- 7 × 6 = -> 42 after the mocked calculate, with the correct request.
- 1 ÷ 0 -> error message returned by the backend.
- sqrt(-1) is sent to the backend and its error is displayed.
- 50 % 200 sends {operation:"percentage",a:50,b:200}.
- double click on = during loading produces only one call.
- success replaces result and expression.
- network error/timeout leaves loading and allows new input.
- unmount during the request produces no state update.

Behavior to preserve:
No arithmetic calculation or domain rule in the frontend; the backend is the source of the result and errors.
Do not change the reducer beyond what is necessary for integration.
Tests live next to the code (useCalculator.test.ts).
Update PROMPTS.md with this prompt.

Definition of done:
npm run lint, npm run build and npm run test:coverage green;
hook coverage >= 85%;
success, backend error, network error, timeout, double submit and unmount flows covered;
the agent asked for my approval via ask_user.
```

**Evaluator checklist:** do 7 × 6 and 1 ÷ 0 pass? Does loading never get stuck? Does a double submit produce a single call?

---

## Prompt 4 - Accessible visual components

```
/frontend-developer

Context:
Frontend step 5. The API and state already exist. Build a responsive and accessible interface without
changing the state machine; components must receive props/be able to test interactions.

Task:
Create components in src/components/:
- Calculator: composite container
- Display: expression line + main display + loading/error
- Keypad: responsive grid
- Button: variants digit/operator/action/equals
- ThemeToggle: light/dark switch
- optionally StatusMessage

Visual behavior:
- Mobile-first layout, body shaped like a device/calculator with rounded corners and a soft shadow.
- Distinct colors for digits, operators, actions and equals.
- Light/dark theme toggle persisted in localStorage.
- Clear hover, pressed and focus-visible states.
- Subtle transition on results and error.
- Expression line, for example "12 × 3 =", above the main value.
- Touch targets >= 44px.
- Responsive grid on desktop and mobile.

Accessibility:
- Use real button elements and type="button".
- Full aria-label on all actions, for example "divide", "square root", "clear", "equals".
- aria-live="polite" for result and error.
- aria-busy in the loading state.
- visible focus with contrast.
- keyboard support: digits, ., +, -, *, /, Enter/Equals, Backspace, Escape.
- do not rely on color alone to indicate errors/states.
- no routes, menus or unnecessary navigation.
- use valid HTML semantics.

Tests:
- renders all expected buttons.
- 7 × 6 = shows 42 with mocked API.
- 1 ÷ 0 shows the returned error.
- clear, backspace and toggle sign.
- keyboard Enter, Backspace and Escape.
- theme toggle changes the theme.
- button labels can be tested, but touch targets cannot be tested visually, so the CSS must comply.

Behavior to preserve:
Do not put state machine rules inside the components.
Preserve the API/hook/components separation.
Do not introduce a heavy UI framework or external assets.
Styling: CSS Modules (*.module.css, one per component) with CSS variables (custom properties) for the
light/dark theme in a global tokens file; no Tailwind, styled-components or component libraries.
Tests live next to the components (*.test.tsx).
Update PROMPTS.md with this prompt.

Definition of done:
npm run lint, npm run build and npm run test:coverage green;
main components covered by tests;
layout conceptually validated in mobile-first CSS;
no obvious semantics/accessibility errors;
the agent asked for my approval via ask_user.
```

**Evaluator checklist:** do 7 × 6 = and 1 ÷ 0 appear correctly? Do keyboard support, live region and labels exist?
Does the layout use touch targets >= 44px and work at mobile/desktop widths?

---

## Prompt 5 - Local end-to-end integration

```
/frontend-developer

Context:
Step 6 of instructions.md. API client, state machine and UI are approved. Now verify the integrated system
on Windows/PowerShell with backend and frontend running simultaneously.

Task:
1. Ensure the backend can be started in calculator-backend on port 8080.
2. Ensure the frontend uses the /api proxy or VITE_API_URL in a configurable way.
3. Adjust CORS only if necessary; prefer the proxy in development.
4. Manually run in the desktop/mobile browser:
   add, subtract, multiply, divide, power, sqrt, percentage, division by zero and invalid input.
5. Confirm that each UI action generates a consistent request, response and request_id in the backend.
6. Test cancellation or a duplicated request when clicking twice.
7. Capture sufficient evidence: URL, status, request/response body and UI observation.

Behavior to preserve:
Do not change the backend HTTP contract.
Do not use fake data in the interface. Network failure must be visible and recoverable.
Fix only what is necessary for integration.
Update PROMPTS.md with this prompt.

Definition of done:
Backend and frontend start and talk through the API;
all main cases return the expected result or error;
proxy/VITE_API_URL working;
browser devtools and backend logs confirmed;
no CORS failure in the expected usage;
the agent asked for my approval via ask_user.
```

**Evaluator checklist:** does the browser flow match the real contract? Does a division by zero show the API error?
Do the logs show a request_id per action?

---

## Prompt 6 - Frontend documentation and README

```
/frontend-developer

Context:
Step 8 of instructions.md. Backend and frontend are already implemented. Write the frontend section
in README.md without deleting the existing backend section.

Task:
Document:
1. Node/npm requirements and versions used.
2. npm install, npm run dev, npm run build, npm run preview.
3. npm test -- --run, npm run test:coverage and npm run lint.
4. VITE_API_URL configuration and the Vite proxy.
5. Contract used: example request and success/error.
6. Supported operations and the definition of percentage.
7. Structure src/api, src/hooks, src/types and src/components, with tests (*.test.ts/tsx) next to the tested files,
   and CSS Modules per component.
8. Design decisions:
   - backend as the source of results
   - reducer/hook for state
   - typed native fetch
   - testable props and components
   - responsive/mobile-first CSS
   - accessibility and keyboard support
9. How to run backend + frontend together in PowerShell.

Behavior to preserve:
Do not invent unverified behavior.
Do not remove backend examples/references already documented.
Do not change code in this step.
Update PROMPTS.md with this prompt.

Definition of done:
README contains all the frontend sections;
commands executed work as described;
decisions on percentage, sqrt and float64 were explained without contradicting the backend;
the agent asked for my approval via ask_user.
```

**Evaluator checklist:** can a reader install and start frontend/backend?
Were the README commands executed? Are the API calls and the definition of percentage correct?

---

## Prompt 7 - Final frontend hardening review

```
/frontend-developer

Context:
Frontend functional, integrated and documented. Run an adversarial review covering UX, accessibility,
performance, tests and types before the final delivery.

Task:
1. Review src/ for responsiveness, semantics, keyboard, loading/error/success states and races.
2. Avoid double submit, setState after unmount, stale closures and effects without cleanup.
3. Confirm there is no duplicated calculation in the frontend.
4. Confirm that timeout/cancellation does not leave the loading state stuck.
5. Configure in vite.config.ts (test.coverage.thresholds) a minimum coverage gate of 85% for
   lines, functions, branches and statements, so that npm run test:coverage FAILS (exit code != 0)
   below that. Prove the gate: show a green run and explain how it fails. Keep a
   script (e.g. check) that chains lint, build and test:coverage.
   Run npm run lint, npm run build, npm test -- --run and npm run test:coverage.
6. Generate or report per-file coverage; fix relevant gaps without artificial tests.
7. Run a manual accessibility audit with keyboard and contrast; use Lighthouse/axe only if available.
8. Check the generated bundle: no unexpected heavy dependencies and no obvious unused assets.
9. Do a visual proof at approximately 1440 px and 390 px.
10. Deliver a list of findings (severity, file, fix applied) and the final gate.

Behavior to preserve:
Do not add out-of-scope features.
Do not loosen tests or lint. Any coverage threshold created here must not be reduced later.
Do not change the API contract.
Update PROMPTS.md with this prompt.

Definition of done:
All gates green and reproducible;
global coverage >= 85% enforced by a threshold in vite.config.ts (test:coverage fails below it);
desktop/mobile and keyboard flow verified;
no obvious a11y/UX errors;
the agent asked for my final approval via ask_user.
```

**Evaluator checklist:** do the gates pass in your terminal? Does the main flow work by click and keyboard?
Was coverage not inflated with trivial tests?

---

## Summary order

| Prompt | Deliverable | instructions.md step |
|--------|-------------|----------------------|
| 0 | Context, tree and initial record | 4 start |
| 1 | Vitest, Testing Library, jsdom and coverage | 4.1 |
| 2 | Typed API client and proxy | 4.2–4.5 |
| 3.1 | Pure calculator reducer | 4.2 |
| 3.2 | useCalculator hook + API client | 4.3 |
| 4 | Responsive and accessible interface | 5 |
| 5 | Backend/frontend integration | 6 |
| 6 | Frontend README | 8 |
| 7 | Final review/hardening | 9 |

## Coverage and quality goals

- Frontend: global coverage >= 85% at the final gate, enforced by a threshold (fails below it).
- Business decisions (division by zero, negative sqrt, etc.) always stay in the backend.
- API client: 200, 400, network error, invalid payload and timeout/cancellation.
- Hook/reducer: >= 85%, flows 7 × 6, 1 ÷ 0, clear/backspace, sign, decimal, chained operations,
  unary operations and loading.
- Build, lint and tests must pass on Windows/PowerShell.

## Frontend acceptance criteria

- [ ] React + TypeScript in `calculator-frontend/`
- [ ] All required operations call `POST /api/v1/calculate`
- [ ] Percentage uses `a% of b` as in the backend
- [ ] Unary square root uses only `a`
- [ ] Display shows loading, success and error
- [ ] Light/dark theme and responsive layout
- [ ] Digits, operators, clear, backspace, sign, equals and keyboard
- [ ] Vitest/Testing Library tests and coverage
- [ ] Lint/build/test green
- [ ] API integrated with proxy or `VITE_API_URL`
- [ ] README updated without removing the backend documentation
- [ ] `PROMPTS.md` records the prompts used
