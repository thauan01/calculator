# PROMPTS.md — Prompts utilizados

Registro dos prompts enviados ao agente de IA durante a construção da calculadora full-stack.

## Backend

### Prompt 0 — Preparação e contexto (`/go-expert`)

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

### Prompt 1 — Verificação do ambiente e tooling de qualidade (`/go-expert`)

```n/go-expert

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

### Prompt 2 — Domínio: erros e operações puras (`/go-expert`)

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

### Prompt 2.1 — Feedback de validação: README com contrato do backend

```
Aprovado (sqrt ignora b). Antes de seguirmos, crie um README.md sobre a nossa aplicação. Coloque as versões das tecnologias,
os passos para rodar nosso app (tanto back quanto front) e já adicione essas decisões como 'contrato' do nosso backend.
TUDO EM INGLES NO README.
```

### Prompt 3 — API HTTP: contrato, handler e validação (`/go-expert`)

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

### Prompt 3.1 — Feedback de validação: módulo sem domínio github e pastas de testes

```
Aprovado (1 MiB). Ajustes antes de seguir:
1. Não devemos importar "github.com/thauan01/calculator/calculator-backend/internal/calculator". O que esse import faz? Precisamos
   ajustar, o domínio github não pode fazer parte do código.
2. Crie uma pasta dentro de calculator e outra dentro de http para abrigar os 'tests'. Ajuste as importações necessárias.
```

### Prompt 4 — Middlewares: recover e CORS (`/go-expert`)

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

### Prompt 5 — Configuração, `Application` e graceful shutdown (`/go-expert`)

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

### Prompt 5.1 — Feedback de validação: `.env` funcional

```
Aprovado. Como rodamos a aplicação agora?
(...) Leia o meu arquivo .env e ajuste para que ele sirva quando a gente rodar o app
```

### Prompt 5.2 — Feedback de validação: loader de `.env` em internal/config

```
Nós iremos fazer sem Docker. Quero que você adicione o loader em internal/config. Não vamos rodar o app via script.
```

### Prompt 5.3 — Mensagem amigável de inicialização

```
Vamos adicionar uma mensagem visual mais amigável ao inciarmos nossa aplicação. Use espaçamento e símbolos (como foguetinho) para deixar
confortável ao humano que está vendo. Sempre em inglês. Deixe explícita a porta que está rodando o app.
```

### Prompt 6 — Marco: verificação completa da API (`/go-expert`)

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

### Prompt 7 — Observabilidade: logger estruturado + espelho no console (`/go-expert`)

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

### Prompt 8 — Middleware de log de resposta e Request ID (`/go-expert`)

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

## Frontend

### Prompt 0 — Preparação e contexto (`/frontend-developer`)

Iniciado o roteiro de prompts do frontend, com leitura do contexto, inventário do scaffold e planejamento da estrutura.

### Prompt 1 — Tooling de testes e scripts (`/frontend-developer`)

```text
/frontend-developer

Context:
Passo 4 do frontend. O Prompt 0 confirmou o estado inicial e o frontend continua sendo apenas o scaffold.
O objetivo deste passo e preparar React Testing Library, Vitest e um gate de qualidade reproduzivel,
sem implementar ainda a calculadora.

Task:
1. Instale como dependencias de desenvolvimento:
   vitest, jsdom, @testing-library/react, @testing-library/jest-dom e @testing-library/user-event.
   Use @vitest/coverage-v8 se for necessario para o relatorio de cobertura.
2. Configure Vitest no Vite (test environment jsdom, setupFiles e cobertura).
3. Adicione scripts package.json: test, test:coverage e talvez check.
4. Crie setup de testes com jest-dom.
5. Crie um teste inicial minimo que prove que Vitest + React Testing Library renderizam um componente.
6. Atualize PROMPTS.md com este prompt.

Behavior to preserve:
Nao implemente componentes da calculadora. Preserve npm run dev, npm run build e npm run lint.
Nao use mocks globais desnecessarios nem cobertura com threshold ainda.
Mantenha lockfile consistente.

Definition of done:
npm run lint passa; npm run build passa; npm test -- --run passa;
npm run test:coverage gera cobertura do projeto; pacote instalado sem vulnerabilidade de manifesto nova
que seja enderecavel neste escopo; o agente pediu minha aprovacao via ask_user.
```

### Prompt 2 — Camada API tipada e testavel (`/frontend-developer`)

```text
/frontend-developer

Context:
Passo 4.1 do frontend. Vitest e Testing Library ja existem. Antes da interface, crie uma camada API tipada e testavel em calculator-frontend/src/api/. Nao chame a API diretamente dos componentes. O nosso backend está em 'calculator-backend' você pode ler o repositório.

Task:
Escreva testes primeiro para:
1. Um request para add com POST, Content-Type application/json e body JSON correto.
2. Resposta 200 com {"result":3} convertida para o tipo esperado.
3. Resposta 400 com {"error":"division by zero"} convertida em um erro de dominio amigavel.
4. Resposta HTTP nao-JSON ou erro sem payload convertido em erro generico seguro.
5. Network failure convertido em uma mensagem clara, sem vazamento de detalhes internos.
6. Abort/cancelamento da requisicao, se implementado no cliente.
7. URL base: /api em desenvolvimento e VITE_API_URL quando configurado.

Implementacao minima:
- Types para Operation, CalculateRequest, CalculateSuccess, CalculateError e CalculatorError.
- Cliente com fetch nativo (sem axios); POST /api/v1/calculate.
- Timeout ou AbortController para evitar requisicoes pendentes indefinidamente.
- Parse seguro da resposta, verificando status e formato esperado.
- Testes do cliente com mocked fetch, sem dependencias externas para HTTP, ao lado do codigo (*.test.ts).
- Arquivos de responsabilidade unica em src/api/ e src/types/.
- Configure o proxy em vite.config.ts: /api -> http://localhost:8080.
- Opcionalmente crie .env.example com VITE_API_URL=/api.

Behavior to preserve:
O frontend nao deve implementar calculos no cliente; o backend continua sendo a fonte do resultado.
Erros exibidos ao usuario devem ser legiveis e nao vazar HTML, stack trace ou resposta bruta.
Nao adicione historico persistente, autenticacao ou backend fake.
Atualize PROMPTS.md com este prompt.

Definition of done:
npm run lint, npm run build e npm run test:coverage verdes;
testes cobrem 200, 400, resposta invalida, network error e timeout/cancelamento;
nenhum componente da UI implementado neste passo;
o agente pediu minha aprovacao via ask_user.
```

### Prompt 2.1 — Feedback de validação: mensagens em inglês e erros vindos do backend

```text
Coloque todas as mensagens em inglês. Não precisamos desse tratamento "Domain Messages".
Vamos simplesmente ler o que o backend está retornando, no caso desses erros. Leia o backend e se certifique.
```

### Prompt 2.2 — Feedback de validação: `.env` único na raiz

```text
Vamos ajustar. Teremos apenas um .env no nosso projeto, e ele será na raiz, no mesmo nível dos projetos front e back.
Unifique dessa forma, e faça os ajustes para que o front leia o .env correto.
```

### Prompt 3.1 — Reducer puro da calculadora (`/frontend-developer`)

```text
/frontend-developer

Context:
Passo 4.2 do frontend. O API client tipado esta aprovado. Crie apenas o reducer puro (sem React, sem fetch,
sem componentes e sem CSS) em src/hooks/calculatorReducer.ts, com tipos em src/types/. O hook que conecta
o reducer ao API client sera o Prompt 3.2.

Task:
Modele um reducer/state machine com states:
- entrada do primeiro operando
- operador selecionado
- entrada do segundo operando
- resultado
- erro
- loading durante request

Defina actions para:
- digit, decimal, toggle-sign, backspace, clear
- select-operation, evaluate, unary-operation
- calculate-request, calculate-success, calculate-error

Comportamento exigido:
- Digitos 0-9 e ponto decimal.
- Operacoes +, -, *, / (apresentadas visualmente como +, −, ×, ÷).
- Operacoes opcionais power, sqrt e percentage.
- C limpa tudo; backspace remove o ultimo caractere; ± troca o sinal.
- Unary sqrt/% marcam o estado como pronto para envio imediato ao backend.
- = marca o estado como pronto para envio ao backend em operacoes binarias.
- Operacoes encadeadas usam o resultado anterior como primeiro operando.
- Regra de negocio no backend: divisao por zero, sqrt de negativo e qualquer outra regra de dominio
  sao decididas apenas pelo backend; o reducer apenas guarda a mensagem de erro recebida.
- A display value nao aceita NaN/Infinity.
- Validacao local apenas de formato de entrada: numero vazio, ponto isolado, expoente excessivo e -0.

Teste tabela-driven (reducer puro, sem mocks de rede):
- 7 × 6 = -> estado pronto para enviar {operation:"multiply",a:7,b:6}; calculate-success com 42 atualiza result e expression.
- calculate-error com "division by zero" -> estado de erro com a mensagem do backend.
- sqrt(-1) e sempre enviado ao backend; o frontend nao o rejeita localmente.
- 50 % 200 no formato da UI: 50% de 200, envia {operation:"percentage",a:50,b:200}.
- backspace, clear, toggle sign, decimal repetido, chained 7 + 2 × 3.
- actions de digito/operacao/evaluate sao ignoradas durante loading.
- recover de erro permite nova entrada.

Behavior to preserve:
Reducer e funcoes puras, sem efeitos colaterais; nao duplique logica em componentes.
Nao faca calculo aritmetico no frontend, exceto parsing, formatacao e transicao da maquina.
Testes ficam ao lado do codigo (calculatorReducer.test.ts), nao em pasta separada.
Atualize PROMPTS.md com este prompt.

Definition of done:
npm run lint, npm run build e npm run test:coverage verdes;
cobertura do reducer >= 85%;
todos os fluxos principais e estados de loading/error cobertos;
a definicao de porcentagem e a regra "decisoes de negocio no backend" (incl. sqrt negativo) estao
explicadas no codigo ou README;
o agente pediu minha aprovacao via ask_user.
```

### Prompt 3.2 — Hook `useCalculator` integrado ao API client (`/frontend-developer`)

```text
/frontend-developer

Context:
Passo 4.3 do frontend. O reducer puro (Prompt 3.1) e o API client tipado (Prompt 2) estao aprovados.
Crie o hook useCalculator em src/hooks/useCalculator.ts, sem importar componentes ou CSS.

Task:
1. Use useReducer com o reducer do Prompt 3.1.
2. Receba o API client por injecao (parametro com default para o cliente real); nao use fetch direto.
3. Quando o estado indicar envio, despache calculate-request, chame o cliente e despache
   calculate-success ou calculate-error.
4. Exponha estado e acoes (digit, decimal, toggleSign, backspace, clear, selectOperation, evaluate,
   unaryOperation) para os componentes.
5. Cancele a requisicao pendente no unmount (AbortController) e nao atualize estado apos unmount.
6. Garanta que loading nunca fique preso em timeout, abort ou erro de rede.

Teste (renderHook + API client mockado):
- 7 × 6 = -> 42 apos mocked calculate, com o request correto.
- 1 ÷ 0 -> mensagem de erro retornada pelo backend.
- sqrt(-1) e enviado ao backend e o erro dele e exibido.
- 50 % 200 envia {operation:"percentage",a:50,b:200}.
- duplo clique em = durante loading gera apenas uma chamada.
- sucesso substitui result e expression.
- erro de rede/timeout sai de loading e permite nova entrada.
- unmount durante a requisicao nao gera atualizacao de estado.

Behavior to preserve:
Nenhum calculo aritmetico nem regra de dominio no frontend; o backend e a fonte do resultado e dos erros.
Nao altere o reducer alem do necessario para integracao.
Testes ficam ao lado do codigo (useCalculator.test.ts).
Atualize PROMPTS.md com este prompt.

Definition of done:
npm run lint, npm run build e npm run test:coverage verdes;
cobertura do hook >= 85%;
fluxos de sucesso, erro do backend, erro de rede, timeout, duplo submit e unmount cobertos;
o agente pediu minha aprovacao via ask_user.
```

### Prompt 4 — Componentes visuais acessíveis (`/frontend-developer`)

```text
/frontend-developer

Context:
Passo 5 do frontend. A API e o estado ja existem. Construa uma interface responsiva e acessivel sem
mudar o estado da maquina; componentes devem receber props/testar interacoes.

Task:
Crie componentes em src/components/:
- Calculator: container composto
- Display: expression line + main display + loading/error
- Keypad: grade responsiva
- Button: variants digit/operator/action/equals
- ThemeToggle: alternancia light/dark
- opcionalmente StatusMessage

Comportamento visual:
- Layout mobile-first, body em forma de dispositivo/calculadora com cantos arredondados e sombra suave.
- Cores distintas para digitos, operadores, acoes e equals.
- Light/dark theme toggle persistido em localStorage.
- Hover, pressed e focus-visible claros.
- Transicao sutil em resultados e erro.
- Expression line, por exemplo "12 × 3 =", acima do valor principal.
- Touch targets >= 44px.
- Responsive grid em desktop e mobile.

Acessibilidade:
- Use elementos button reais e type="button".
- aria-label completo em todas as acoes, por exemplo "divide", "square root", "clear", "equals".
- aria-live="polite" para resultado e erro.
- aria-busy no estado loading.
- foco visivel em contraste.
- suporte de teclado: digits, ., +, -, *, /, Enter/Equals, Backspace, Escape.
- nao dependa apenas de cor para indicar erros/estados.
- sem rota, menu ou navegao desnecessarios.
- use semantica HTML valida.

Testes:
- renderiza todos os botoes esperados.
- 7 × 6 = mostra 42 com API mocked.
- 1 ÷ 0 mostra o erro retornado.
- raiz quadrada de 4 é igual a 2
- 10 elevado a potência 2 é igual a 100
- clear, backspace e toggle sign.
- keyboard Enter, Backspace e Escape.
- theme toggle altera o tema.
- botoes possuem labels e touch targets nao podem ser testados visualmente, mas o CSS deve cumprir.

Behavior to preserve:
Nao coloque regras da maquina dentro dos componentes.
Preserve a separacao API/hook/componentes.
Nao introduza UI framework pesado ou assets externos.
Estilo: CSS Modules (*.module.css, um por componente) com variaveis CSS (custom properties) para o tema
light/dark em um arquivo global de tokens; sem Tailwind, styled-components ou libs de componentes.
Testes ficam ao lado dos componentes (*.test.tsx).
Atualize PROMPTS.md com este prompt.

Definition of done:
npm run lint, npm run build e npm run test:coverage verdes;
componentes principais cobertos por testes;
layout validado conceptualmente em CSS mobile-first;
nenhum erro obvio de semantica/acessibilidade;
o agente pediu minha aprovacao via ask_user.
```
