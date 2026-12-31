# PROMPTS-BACKEND.md — Roteiro de prompts do Backend (skill `/go-expert`)

Roteiro passo-a-passo para construir o backend da calculadora **sem escrever código manualmente**: cada prompt abaixo deve ser colado no agente, **um por vez, na ordem**. Fontes: [doc.md](./doc.md) (desafio), [instructions.md](./instructions.md) (plano de execução) e [.github/skills/go-expert-skill/SKILL.md](./.github/skills/go-expert-skill/SKILL.md) (padrões obrigatórios).

## Estado do ambiente (já verificado)

| Item | Estado |
|------|--------|
| Go | `go1.27.5 windows/amd64`, instalado em `%LOCALAPPDATA%\go-sdk\go\bin` e adicionado ao PATH do usuário (**abra um novo terminal** para enxergar) |
| Node / npm | `v26.15.1` / `11.21.3` |
| Backend (boilerplate) | `calculator-backend/` — `go.mod` (módulo `github.com/thauan01/calculator/calculator-backend`) + `cmd/server/main.go` (apenas imprime uma mensagem). `go build` e `go vet` passam |
| Frontend (boilerplate) | `calculator-frontend/` — Vite + React 19 + TS. `npm run build` e `npm run lint` passam (sem Vitest ainda, faz parte do plano do front) |

> **Divergência a notar:** `instructions.md` fala em `/backend` e `/frontend`; as pastas reais são `calculator-backend` e `calculator-frontend`. Os prompts abaixo usam os nomes reais.

## Como usar

1. Cada prompt segue a estrutura `Context / Task / Behavior to preserve / Definition of done` e começa invocando a skill (`/go-expert`) para que o agente aplique SOLID, limites de tamanho, gates de ferramentas etc.
2. Todo passo termina com um **GATE DE VALIDAÇÃO HUMANA**: o agente deve parar, resumir e pedir sua aprovação (`ask_user`). Só avance quando aprovar.
3. A coluna "Checklist do avaliador" de cada passo é para **você** (parte humana) conferir antes de aprovar.
4. Registre cada prompt realmente usado em `PROMPTS.md` (entregável do desafio) — o Prompt 0 já configura isso.

## Decisões que precisam da sua aprovação (leia antes do Prompt 1)

A skill `go-expert` e o `instructions.md` conflitam em alguns pontos. Proposta de resolução (altere aqui se discordar; os prompts já seguem esta proposta):

| Tema | Skill `go-expert` | `instructions.md` | Proposta adotada |
|------|-------------------|-------------------|------------------|
| Dependências | libs externas (Prometheus, OTel) | somente stdlib | **Somente stdlib** (o desafio pede simplicidade) |
| `/metrics` e OpenTelemetry | obrigatórios | não citados ("sem features extras") | **Fora do escopo**; documentar no README como decisão consciente |
| `/readyz` | obrigatório | só `/healthz` | **Incluir** `/readyz` (custo ~zero, sem banco) |
| Estrutura | por domínio, `Application` struct, `main()` < 20 linhas | `cmd/server`, `internal/calculator`, `internal/http`, `internal/observability` | **Combinar**: estrutura do instructions + `Application` struct/`main()` curto da skill |
| Lint/vuln | `golangci-lint`, `govulncheck` | `go vet`, `go test -race -cover` | **Usar todos** (instalar via `go install`) |
| Correlação | `traceId` | `X-Request-ID` | **`request_id`** (aceitar `X-Request-ID`); sem tracing distribuído |

---

## Prompt 0 — Preparação e contexto

```
/go-expert

Context:
Estamos construindo o backend (Go) da calculadora full-stack descrita em doc.md, seguindo o plano de instructions.md
e os padrões da skill go-expert (.github/skills/go-expert-skill/SKILL.md).
Premissas fixas: pasta calculator-backend (não /backend), módulo github.com/thauan01/calculator/calculator-backend,
somente biblioteca padrão, Windows/PowerShell. Conflitos já conhecidos entre skill e instructions.md:
stdlib vs Prometheus/OTel, /readyz, estrutura de pastas, traceId vs request_id.

Task:
Leia doc.md, instructions.md e a SKILL.md por completo e responda:
1. Um resumo (máx. 10 linhas) do que o backend precisa entregar.
2. Os pontos em que a skill e o instructions.md conflitam e como você propõe resolvê-los.
3. A árvore final de pastas e arquivos que pretende criar em calculator-backend/, com 1 linha de responsabilidade por arquivo.
Crie o arquivo PROMPTS.md na raiz (se não existir) e passe a registrar nele cada prompt que eu enviar.

Behavior to preserve:
Não escreva código nem altere nenhum arquivo existente; o único arquivo que pode ser criado é PROMPTS.md.
Não proponha dependências externas. Não avance para o próximo passo sem minha aprovação.

Definition of done:
Resumo, lista de conflitos com proposta de resolução e árvore de arquivos apresentados; PROMPTS.md criado;
o agente parou e pediu minha validação via ask_user.
```

**Checklist do avaliador:** a árvore respeita "domínio separado de HTTP"? Nenhuma dependência externa foi proposta? O agente parou e perguntou?

---

## Prompt 1 — Verificação do ambiente e tooling de qualidade

```
/go-expert

Context:
Passo 1 do backend. calculator-backend contém apenas o boilerplate (go.mod + cmd/server/main.go que imprime uma mensagem).
Go 1.27.5 já está instalado e no PATH. A skill go-expert exige os gates: gofmt, go vet, golangci-lint, go test -race, govulncheck.
Ainda não existe código de negócio.

Task:
1. Confirme `go version`, `go env GOPATH GOFLAGS` e que `go build ./...` e `go vet ./...` passam em calculator-backend.
2. Verifique se golangci-lint e govulncheck estão instalados; se não, instale via `go install`
   (golangci-lint na versão estável mais recente compatível com o meu Go; govulncheck@latest) e confirme que estão no PATH.
3. Crie .golangci.yml em calculator-backend conforme a skill (errcheck, govet, staticcheck, ineffassign, unused, gofmt, goimports,
   misspell, unconvert, unparam, gosec, bodyclose, noctx), ajustando linters renomeados/removidos na versão instalada
   (ex.: gosimple incorporado ao staticcheck) e explicando cada ajuste.
4. Crie um Makefile OU scripts/check.ps1 (o que funcionar no Windows; justifique) com os alvos: lint (gofmt -l, go vet, golangci-lint),
   test (-race -coverprofile=coverage.out + go tool cover -func), build e check (lint + test + govulncheck).
5. Confirme que o .gitignore da raiz cobre binários, coverage.out, node_modules e dist.
6. Rode o alvo `check` e mostre a saída.

Behavior to preserve:
Não crie código de negócio. Não altere go.mod nem o main.go existente. Não esconda falhas: se `-race` falhar por falta de
CGO/compilador C no Windows, diga isso claramente e proponha alternativa. Registre o prompt em PROMPTS.md.

Definition of done:
`golangci-lint --version` e `govulncheck -version` respondem; .golangci.yml e o script de checks existem; o alvo `check` roda
(verde, ou com a limitação do -race explicitamente documentada); .gitignore confere; o agente pediu minha validação via ask_user.
```

**Checklist do avaliador:** `golangci-lint --version` e `govulncheck -version` respondem? O `check` roda sem erro? Se `-race` não funcionou, a explicação é honesta?

---

## Prompt 2 — Domínio: erros e operações puras

```
/go-expert

Context:
Passo 2.1 do backend: camada de domínio em calculator-backend/internal/calculator, somente stdlib. O tooling do Prompt 1
(golangci-lint, script de checks) já existe. O domínio será consumido depois pela camada HTTP e não pode conhecer HTTP.
Operações exigidas pelo desafio: add, subtract, multiply, divide; opcionais: power, sqrt, percentage.

Task:
Escreva TESTES PRIMEIRO (table-driven, t.Run) e depois a implementação mínima para passá-los:
- Funções puras (float64 -> (float64, error)): Add, Subtract, Multiply, Divide, Power, Sqrt, Percentage.
- errors.go com sentinelas exportados: ErrDivisionByZero, ErrNegativeSqrt, ErrInvalidInput (e ErrOverflow se fizer sentido);
  use errors.Is/%w; mensagens em minúsculas e sem PII.
- Entrada ou resultado NaN/±Inf vira erro, nunca é retornado.
- Defina Percentage (ex.: a% de b), documente em um comentário curto e me diga qual escolheu.
- Power: trate 0^negativo, base negativa com expoente fracionário (NaN) e overflow. Divide: divisor 0 (inclusive -0) => ErrDivisionByZero.
- Tipo `Operation` (string) com constantes e um registro/mapa de operações para resolver por nome SEM switch gigante
  (Strategy/Open-Closed), distinguindo unárias (sqrt) de binárias.
- Fachada pequena `Service` com um método Calculate que valide aridade (sqrt não exige b; binárias exigem a e b)
  e devolva ErrInvalidInput/ErrUnknownOperation.
- Um conceito por arquivo (errors.go, operations.go, service.go), funções < 50 linhas.
Casos obrigatórios: 0.1+0.2 (tolerância), negativos, zero, MaxFloat64*2, 1/0, 0/0, sqrt(-1), sqrt(0), 0^-1, (-8)^(1/3),
NaN/Inf como entrada, operação desconhecida, aridade errada.

Behavior to preserve:
Nenhum import de net/http nem de qualquer pacote externo no domínio. Não crie handlers, middlewares nem main novo.
Não use //nolint. Registre o prompt em PROMPTS.md.

Definition of done:
`gofmt -l .` sem saída; `go vet ./...` e `golangci-lint run` limpos; `go test ./... -race -cover` verde com cobertura >= 95% em
internal/calculator; todos os casos obrigatórios cobertos; a definição de Percentage foi explicada; o agente pediu minha validação via ask_user.
```

**Checklist do avaliador:** o pacote não importa `net/http`? Há erro para todos os casos de borda? O agente explicou a definição de porcentagem e a precisão de `float64`? Cobertura do pacote ≥ 95%?

---

## Prompt 3 — API HTTP: contrato, handler e validação

```
/go-expert

Context:
Passo 2.2 do backend: camada HTTP em calculator-backend/internal/http, somente stdlib (net/http, roteamento do Go 1.22+).
O domínio (internal/calculator, com Service e erros sentinela) já está validado. Middlewares de log/CORS/recover virão nos próximos prompts.

Task:
TESTES PRIMEIRO com httptest (table-driven), depois a implementação do contrato:
- POST /api/v1/calculate com {"operation":"add","a":1,"b":2} => 200 {"result":3}.
- Erros sempre em JSON {"error":"mensagem"}; Content-Type: application/json em TODAS as respostas.
- 400: JSON malformado, campos desconhecidos (DisallowUnknownFields), campo obrigatório ausente (diferenciar "a":0 de "a" ausente via ponteiros),
  operação desconhecida e erros de domínio (divisão por zero, raiz negativa, entrada inválida).
- 405 (com header Allow) e 404 também em JSON; 413 acima do limite (http.MaxBytesReader, me diga o valor escolhido, ex.: 1 MB);
  415 se Content-Type não for application/json; rejeitar corpo com mais de um JSON.
- Mapear erro de domínio -> status HTTP em UM único lugar (errors.Is), sem vazar erros internos; inesperado => 500 genérico.
- GET /healthz => 200 {"status":"healthy"} e GET /readyz => 200 {"status":"ready"}.
Design: handler depende de uma interface pequena (Calculator, 1 método) definida no pacote http (DIP/ISP); construtor NewServer/NewRouter
com functional options; writeJSON/writeError e DTOs em arquivos separados do domínio; roteador composável com tipo
Middleware func(http.Handler) http.Handler e função Chain. Teste com um fake da interface e com o Service real em um teste de integração leve.

Behavior to preserve:
O domínio não pode ser alterado nem passar a importar net/http. Não crie ainda middlewares de log, CORS ou recover.
Somente stdlib; arquivos < 300 linhas, funções < 50 linhas; comentários só onde necessário. Registre o prompt em PROMPTS.md.

Definition of done:
`gofmt -l .`, `go vet ./...` e `golangci-lint run` limpos; `go test ./... -race -cover` verde; cada status do contrato
(200/400/404/405/413/415/500) tem ao menos um teste; `{"a":0}` é aceito e `{}` é rejeitado; 404/405 saem em JSON;
o agente pediu minha validação via ask_user.
```

**Checklist do avaliador:** consigo ler o contrato e achar cada status code testado? `{"a":0}` é aceito e `{}` é rejeitado? 404/405 vêm em JSON?

---

## Prompt 4 — Middlewares: recover e CORS

```
/go-expert

Context:
Passo 2.3 do backend. A API HTTP já responde ao contrato e define o tipo Middleware e a função Chain (Prompt 3).
O frontend (Vite, outra origem) precisará chamar a API, então CORS é necessário. A observabilidade (Prompts 7–8) vai plugar logs no recover depois.

Task:
Testes primeiro, depois dois middlewares em arquivos separados (em internal/http/middleware ou no pacote http; justifique a escolha), somente stdlib:
1. Recover: captura panic e responde 500 {"error":"internal server error"} sem vazar detalhes; expõe um ponto de extensão
   (callback/logger injetado) para o log de panic com stack trace ser ligado depois.
2. CORS configurável por CORS_ALLOWED_ORIGINS (lista separada por vírgula; "*" permitido; vazio = bloqueia cross-origin).
   Preflight OPTIONS => 204 com Allow-Methods/Allow-Headers (Content-Type, X-Request-ID) e Vary: Origin.
   Origem não permitida não recebe headers CORS.
Cada middleware: construtor com opções e uma única responsabilidade.
Testes: panic => 500 JSON; origem permitida / não permitida / curinga; preflight; ausência de header Origin.

Behavior to preserve:
O contrato e os testes do Prompt 3 continuam passando sem alteração. O corpo do 500 nunca contém a mensagem do panic.
Sem dependências externas, sem //nolint. Registre o prompt em PROMPTS.md.

Definition of done:
`gofmt -l .`, `go vet ./...` e `golangci-lint run` limpos; `go test ./... -race -cover` verde; todos os cenários de teste listados cobertos;
preflight não cai em 405; o agente pediu minha validação via ask_user.
```

**Checklist do avaliador:** o corpo do 500 não contém a mensagem do panic? O preflight não exige autenticação nem cai no 405?

---

## Prompt 5 — Configuração, `Application` e graceful shutdown

```
/go-expert

Context:
Passo 2.4 do backend. Domínio, API HTTP, recover e CORS já existem. Falta o bootstrap exigido pela skill go-expert:
Application struct com NewApplication()/Run()/Shutdown(), main() com menos de 20 linhas e graceful shutdown com timeout configurável.
Somente stdlib. A configuração vem de variáveis de ambiente.

Task:
1. internal/config: struct Config carregada do ambiente com defaults e validação (erros com %w):
   PORT (8080), CORS_ALLOWED_ORIGINS, LOG_LEVEL (info), LOG_CONSOLE (true), SHUTDOWN_TIMEOUT (ex.: 10s), SERVICE_VERSION (dev),
   e timeouts do http.Server (ReadHeaderTimeout, ReadTimeout, WriteTimeout, IdleTimeout; gosec exige ReadHeaderTimeout).
   Testes: defaults, valores válidos, valores inválidos (PORT="abc", LOG_LEVEL="x").
2. Application (em cmd/server ou internal/app; justifique): NewApplication() monta as dependências em ordem; Run() sobe o servidor e bloqueia até
   SIGINT/SIGTERM (signal.NotifyContext) ou erro; Shutdown(ctx) encerra com timeout configurável (defer cancel).
3. main() com MENOS de 20 linhas, chamando NewApplication/Run e saindo com os.Exit(1) em erro; nenhum os.Exit fora do main.
4. Erros de inicialização embrulhados com contexto (%w) e propagados até o main.
5. Teste de Run/Shutdown: listener injetável em porta efêmera, request em /healthz, cancelar o contexto e verificar que Run retorna sem erro dentro do timeout.
6. Verificação manual: `go run ./cmd/server`, `curl.exe -i http://localhost:8080/healthz` e Ctrl+C.

Behavior to preserve:
Os testes e o contrato dos prompts anteriores continuam verdes. A porta padrão continua 8080. Nada de os.Exit/panic fora do main,
nada de //nolint para complexidade, sem dependências externas. Registre o prompt em PROMPTS.md.

Definition of done:
`gofmt -l .`, `go vet ./...` e `golangci-lint run` limpos; `go test ./... -race -cover` verde; `main()` com < 20 linhas;
Ctrl+C encerra com shutdown limpo (mostrar a saída); o servidor usa ReadHeaderTimeout; o agente pediu minha validação via ask_user.
```

**Checklist do avaliador:** `main()` tem < 20 linhas? Ctrl+C encerra com mensagem limpa? Existe `ReadHeaderTimeout`?

---

## Prompt 6 — Marco: verificação completa da API (Passo 2 do instructions)

```
/go-expert

Context:
Fechamento do Passo 2 do backend (domínio, API, recover/CORS, config e Application prontos). Antes de adicionar observabilidade,
precisamos de uma verificação independente de que tudo funciona de verdade, e de uma revisão contra a "New Service Checklist" da skill go-expert.
Decisões conscientes já aprovadas: /metrics, OpenTelemetry e traceId ficam fora do escopo.

Task:
1. Rode o gate completo: gofmt -l . (sem saída), go vet ./..., golangci-lint run, go test ./... -race -coverprofile=coverage.out,
   go tool cover -func=coverage.out, govulncheck ./...
2. Suba o servidor e execute com curl.exe uma tabela de chamadas reais (comando, status e corpo): add, subtract, multiply, divide, power,
   sqrt, percentage; divisão por zero; sqrt de negativo; JSON inválido; campo desconhecido; operação desconhecida; GET em
   /api/v1/calculate; rota inexistente; corpo gigante; Content-Type errado; preflight OPTIONS com Origin.
3. Revise o próprio código contra a "New Service Checklist": o que foi atendido, o que foi adiado (e por quê) e dívida técnica.
4. Reporte a cobertura por pacote e aponte lacunas.

Behavior to preserve:
Não adicione funcionalidades nem refatore sem necessidade; só corrija o que a verificação mostrar quebrado, e relate cada correção.
Não reduza testes nem afrouxe linters para passar nos gates. Registre o prompt em PROMPTS.md.

Definition of done:
Todos os gates verdes com a saída exibida; tabela de curls reais cobrindo todo o contrato (200/400/404/405/413/415 e preflight);
checklist da skill preenchido com justificativas; cobertura total >= 85% com lacunas listadas;
o agente pediu minha validação via ask_user.
```

**Checklist do avaliador:** a tabela de curls cobre todos os erros do contrato? As exceções à skill estão justificadas? Cobertura total aceitável (≥ 85%)?

---

## Prompt 7 — Observabilidade: logger estruturado + espelho no console

```
/go-expert

Context:
Passo 3.1 do backend (observabilidade). Requisito: TODA resposta JSON da API deve ser publicada nos logs, com um log equivalente no console.
A API e o bootstrap já existem e a Config já tem LOG_LEVEL e LOG_CONSOLE. Somente stdlib (log/slog). Este prompt cria apenas o pacote de logging;
a integração com o HTTP é o próximo prompt.

Task:
Em calculator-backend/internal/observability, testes primeiro:
1. Logger estruturado com slog.JSONHandler (timestamp UTC ISO-8601, level em maiúsculas, service{name,version,environment} conforme a skill, msg).
2. Segundo handler (fan-out/Composite/Decorator) que, para CADA registro estruturado, imprime automaticamente a linha legível no stdout;
   nenhuma chamada de log pode existir em apenas uma das saídas. Formatos EXATOS:
   [INFO] server started on :8080 | [REQ] <id> POST /api/v1/calculate <corpo> | [RES] <id> 200 3ms <json> |
   [ERR] <id> 400 1ms <json> | [PANIC] <id> <mensagem> | [INFO] server shutting down (signal: interrupt)
3. LOG_LEVEL (debug|info|warn|error) controla o nível; LOG_CONSOLE (default true) liga/desliga só o espelho do console.
4. Camada de redação: nunca registrar Authorization, Cookie nem headers sensíveis; função de redaction testada;
   explique por que ela existe mesmo sem PII neste domínio.
5. Truncar corpos logados em 4 KB com marcador explícito (ex.: "...[truncated N bytes]"), sem quebrar UTF-8 nem o JSON do log.
6. Interface pequena de Logger para que middlewares dependam de abstração.
Testes com buffer: cada entrada estruturada gera a linha de console; formato exato de cada linha; LOG_CONSOLE=false remove só o console;
níveis; truncamento; redaction.

Behavior to preserve:
Não integrar ao HTTP ainda e não alterar o comportamento da API, do domínio nem da config existentes. Somente stdlib; sem //nolint;
funções < 50 linhas, arquivos < 300 linhas. Registre o prompt em PROMPTS.md.

Definition of done:
`gofmt -l .`, `go vet ./...` e `golangci-lint run` limpos; `go test ./... -race -cover` verde; existe um único ponto de código que garante
"toda entrada estruturada tem espelho no console"; os formatos de linha batem com a tabela do instructions.md (Passo 3);
o agente pediu minha validação via ask_user.
```

**Checklist do avaliador:** há um único ponto que garante "toda entrada tem espelho"? Os formatos de linha batem com a tabela do `instructions.md` (Passo 3)?

---

## Prompt 8 — Middleware de log de resposta e Request ID

```
/go-expert

Context:
Passo 3.2 do backend. O pacote internal/observability (logger JSON + espelho no console) já existe, assim como os middlewares Recover e CORS
e a Application. Falta ligar tudo ao HTTP para que cada resposta JSON seja logada, com correlação por request_id. Somente stdlib.

Task:
Testes primeiro (httptest + buffer de log), depois:
1. Middleware RequestID: usa X-Request-ID recebido (validar tamanho máximo e caracteres seguros, contra log injection) ou gera um novo
   (crypto/rand, hex); guarda no context.Context e SEMPRE devolve no header X-Request-ID da resposta.
2. Wrapper de http.ResponseWriter que captura status (default 200), bytes e o CORPO COMPLETO da resposta (buffer limitado),
   preservando http.Flusher/Unwrap quando aplicável, sem alterar o que é enviado ao cliente.
3. Middleware de logging: registra a request (request_id, method, path, corpo limitado a 4 KB, lendo e RESTAURANDO o body)
   e a resposta (request_id, status, latency_ms, response = JSON completo como retornado); INFO para 2xx/3xx, WARN para 4xx,
   ERROR para 5xx, com o campo error extraído do JSON de erro.
4. Integrar o Recover ao logger: panic => level=ERROR com panic e stack trace (runtime/debug.Stack) e linha [PANIC] no console;
   o cliente continua recebendo 500 JSON genérico com X-Request-ID.
5. Cadeia: RequestID -> Logging -> Recover -> CORS -> router; explique e teste por que o Recover fica dentro do Logging
   (para a resposta 500 do panic também ser logada).
6. Application emite "server started" (port, version) e "server shutting down" (signal).
Testes obrigatórios: corpo logado idêntico byte a byte ao retornado; linha de console para cada entrada estruturada; request_id igual
entre log de request, de response e header; X-Request-ID de entrada respeitado e um malicioso (com quebra de linha) substituído;
truncamento; 400/404/405/413/500 no nível certo; panic; health checks (decida e documente; sugestão: logar em DEBUG).
Verificação manual com curl.exe (sucesso e erro) mostrando log JSON e linha de console lado a lado.

Behavior to preserve:
O contrato da API (status, corpos, headers existentes) e todos os testes anteriores permanecem inalterados; o corpo enviado ao cliente não muda
por causa do log. Nada de headers sensíveis nos logs. Sem dependências externas, sem //nolint. Registre o prompt em PROMPTS.md.

Definition of done:
`gofmt -l .`, `go vet ./...`, `golangci-lint run`, `go test ./... -race -cover` e `govulncheck ./...` limpos/verdes; todos os testes
obrigatórios passam; a demonstração manual mostra [REQ]/[RES]/[ERR] com o mesmo request_id e o JSON completo; o agente pediu minha validação via ask_user.
```

**Checklist do avaliador:** o log de `[RES]` contém o JSON completo? Um `X-Request-ID` com `\n` é rejeitado? O 500 de panic aparece nos logs?

---

## Prompt 9 — Revisão final do backend (hardening)

```
/go-expert

Context:
Backend funcionalmente completo (domínio, API, recover/CORS, config/Application, observabilidade). Antes de seguir para Docker e documentação,
precisa de uma revisão adversarial contra os anti-patterns e a "New Service Checklist" da skill go-expert.

Task:
Revise calculator-backend e corrija o que encontrar:
1. Anti-patterns da skill: funções > 50 linhas, arquivos > 300 linhas com múltiplas responsabilidades, //nolint de complexidade, erros sem %w,
   os.Exit fora do main, context ignorado, organização por camada técnica em vez de domínio.
2. Segurança: limites de corpo e timeouts, log injection, vazamento de erros internos, X-Content-Type-Options: nosniff, gosec limpo.
3. Concorrência: goroutines vazando, estado compartilhado sem mutex, `go test -race -count=3`.
4. Testes: casos duplicados, testes frágeis (dependentes de tempo ou porta fixa), lacunas de cobertura; gerar coverage.out e coverage.html (ignorados no git).
5. Gate completo: gofmt, vet, golangci-lint, test -race -cover, govulncheck e `go build -o bin/server ./cmd/server`.
6. Subir o binário e confirmar GET /healthz, POST /api/v1/calculate (sucesso e erro) e os logs conforme especificado.
Entregue: lista de achados (severidade, arquivo, correção aplicada), saídas dos gates e cobertura final por pacote.

Behavior to preserve:
Não adicione features. O contrato da API, o formato dos logs e os testes existentes continuam válidos; qualquer mudança de comportamento
deve ser explicitamente reportada. Não suprima achados com //nolint nem afrouxe a configuração do linter. Registre o prompt em PROMPTS.md.

Definition of done:
Todos os gates verdes e reproduzíveis por mim com o mesmo script de checks; nenhum //nolint de complexidade; relatório de achados entregue;
binário compilado responde como esperado; cobertura final reportada; o agente pediu minha validação final do backend via ask_user.
```

**Checklist do avaliador:** nenhum `//nolint` de complexidade? Gates verdes e reproduzíveis por mim?

---

## Prompt 10 — Dockerfile do backend (opcional)

```
/go-expert

Context:
Passo 7 do backend (opcional no desafio: Dockerfile para rodar a aplicação). O backend já está validado, escuta em PORT (default 8080),
expõe /healthz e é configurado por variáveis de ambiente. O frontend terá seu próprio Dockerfile e um docker-compose depois.

Task:
Crie calculator-backend/Dockerfile multi-stage:
1. Build com a MESMA versão do Go do go.mod (imagem oficial golang), CGO_ENABLED=0, -trimpath e -ldflags "-s -w"
   (injetar SERVICE_VERSION via -ldflags -X se fizer sentido), copiando go.mod antes do código para aproveitar o cache.
2. Imagem final distroless/static (ou alpine; justifique), usuário não-root, EXPOSE 8080, HEALTHCHECK coerente com /healthz
   (se não houver curl, explique a alternativa, ex.: subcomando do próprio binário, ou omita e justifique).
3. .dockerignore (bin, coverage*, .git, *.md se aplicável).
4. `docker build`, `docker run -p 8080:8080`, curl em /healthz e POST /api/v1/calculate; mostrar os logs do container e o tamanho da imagem.

Behavior to preserve:
Não altere o código Go nem o comportamento da API para acomodar o Docker (salvo algo estritamente necessário, que deve ser reportado).
O `go run`/binário local continuam funcionando. Sem secrets na imagem. Se o Docker não estiver instalado ou o daemon estiver parado,
diga isso claramente e NÃO declare a imagem validada. Registre o prompt em PROMPTS.md.

Definition of done:
Imagem constrói; o container roda como não-root e responde em /healthz e /api/v1/calculate; os logs aparecem no stdout do container;
tamanho final informado (esperado: dezenas de MB); o agente pediu minha validação via ask_user.
```

**Checklist do avaliador:** o container roda como não-root? A imagem é pequena (dezenas de MB)? O Docker foi realmente executado?

---

## Prompt 11 — Documentação do backend (insumo para o README)

```
/go-expert

Context:
Passo 8 (parte backend). O backend está validado e, opcionalmente, containerizado. O desafio exige um README com setup, como executar,
exemplos de chamadas à API e decisões de design. O frontend (calculator-frontend) escreverá sua própria seção.

Task:
Escreva a seção de backend do README.md na raiz (crie o README se não existir) com:
pré-requisitos (versão do Go); setup; como executar (go run e binário); variáveis de ambiente (tabela com defaults);
como rodar testes/lint/cobertura; referência da API (cada endpoint com exemplos curl.exe REAIS de sucesso e erro, todos executados por você,
com a saída verdadeira); formato dos logs (JSON de exemplo e a linha de console equivalente de cada evento); estrutura de pastas;
decisões de design: separação domínio/HTTP, somente stdlib, erros sentinela, limitações de float64, POST único vs. endpoints por operação,
ordem dos middlewares e por que /metrics e OpenTelemetry ficaram fora do escopo.

Behavior to preserve:
Não apague nem reescreva conteúdo existente do README (por exemplo, a seção do frontend). Não altere código. Não invente comportamento:
toda afirmação deve estar verificada no código ou em uma execução real. Registre o prompt em PROMPTS.md.

Definition of done:
Seção de backend completa no README; todos os exemplos de curl foram executados e as saídas coladas são reais; todas as variáveis de ambiente
listadas existem no código; comandos de teste/lint/cobertura do README funcionam como descritos; o agente pediu minha validação via ask_user.
```

**Checklist do avaliador:** copie e execute 3 exemplos do README — as saídas batem? As variáveis de ambiente listadas existem no código?

---

## Ordem resumida e mapeamento com instructions.md

| Prompt | Entrega | Passo em instructions.md |
|--------|---------|--------------------------|
| 0 | Contexto, plano, `PROMPTS.md` | 1 |
| 1 | Ambiente + lint/vuln + script de checks | 1 / 2.6 |
| 2 | Domínio (erros + operações) | 2.2 |
| 3 | API HTTP (contrato + validação) | 2.3 |
| 4 | Recover + CORS | 2.3 |
| 5 | Config + `Application` + shutdown | 2.4 |
| 6 | Verificação do Passo 2 | 2.5–2.6 |
| 7 | Logger estruturado + espelho console | 3.1–3.7 |
| 8 | Middleware de resposta + Request ID | 3.2–3.4, 3.8–3.9 |
| 9 | Hardening e revisão final | 9 |
| 10 | Dockerfile (opcional) | 7 |
| 11 | README do backend | 8 |

## Critérios de aceite do backend (para você, avaliador)

- [ ] `go build`, `gofmt -l .`, `go vet`, `golangci-lint run`, `go test -race -cover`, `govulncheck` passam
- [ ] `main()` < 20 linhas; domínio sem `net/http`; somente stdlib
- [ ] Todos os erros do contrato (400/404/405/413/415/500) em JSON `{"error":...}`
- [ ] Cada resposta gera log JSON completo **e** linha de console equivalente, com `request_id` consistente
- [ ] Shutdown gracioso confirmado com Ctrl+C
- [ ] `PROMPTS.md` contém todos os prompts usados
- [ ] README (seção backend) verificado executando seus exemplos
