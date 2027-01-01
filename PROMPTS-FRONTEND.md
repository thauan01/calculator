# PROMPTS-FRONTEND.md - Roteiro de prompts do Frontend (skill `/frontend-developer`)

Roteiro passo-a-passo para construir o frontend da calculadora **sem escrever código manualmente**:
cada prompt abaixo deve ser colado no agente, um por vez e na ordem. Fontes:
[doc.md](./doc.md), [instructions.md](./instructions.md),
[PROMPTS-BACKEND.md](./PROMPTS-BACKEND.md) e
[.github/skills/frontend-developer-skill/SKILL.md](./.github/skills/frontend-developer-skill/SKILL.md).

## Estado do ambiente

| Item | Estado |
|------|--------|
| Frontend | `calculator-frontend/` - Vite + React 19.3.1 + TypeScript 7.1.2 |
| Backend | `calculator-backend/` implementado e validado em passos anteriores |
| API | `POST http://localhost:8080/api/v1/calculate`, `GET /healthz` e `GET /readyz` |
| Proxy pretendido | `/api` -> `http://localhost:8080` no Vite |
| Estilo atual | scaffold padrão do Vite; ainda não existe a calculadora |
| Testes front atuais | Vitest e Testing Library ainda não estão instalados |
| Node / npm | `26.15.1` / `11.21.3` |

Os nomes reais das pastas são `calculator-backend` e `calculator-frontend`. Não use `/backend`
ou `/frontend` como caminhos absolutos.

## Como usar

1. Use `/frontend-developer` em todo prompt de implementação ou revisão do frontend.
2. Cada prompt segue `Context / Task / Behavior to preserve / Definition of done`.
3. Todo passo termina com um **GATE DE VALIDAÇÃO HUMANA**: o agente deve resumir o trabalho,
   mostrar os arquivos alterados e os resultados dos comandos, e parar com `ask_user`.
4. Não avance enquanto o usuário não aprovar o gate.
5. Registre cada prompt realmente usado em `PROMPTS.md`, sem apagar registros existentes.
6. Nao misture passos: o objetivo e entregar pequenas mudancas verificaveis.

## Contrato entre frontend e backend

- Base URL de desenvolvimento: proxy `/api` para `http://localhost:8080`.
- Alternativa configuravel: `VITE_API_URL`.
- Request:
  `POST /api/v1/calculate`
  `Content-Type: application/json`
  `{"operation":"add","a":1,"b":2}`
- Operacoes: `add`, `subtract`, `multiply`, `divide`, `power`, `sqrt`, `percentage`.
- Porcentagem: `a percent of b`, ou seja, `a * b / 100`.
- Sucesso: `200 {"result":3}`.
- Erro: `400 {"error":"division by zero"}` e os demais erros documentados pelo backend.
- `sqrt` exige apenas `a`; as demais operacoes binarias exigem `a` e `b`.

---

## Prompt 0 - Preparacao e contexto do frontend

```
/frontend-developer

Context:
Estamos construindo o frontend React + TypeScript da calculadora full-stack descrita em doc.md e
instructions.md. O frontend real fica em calculator-frontend/. O backend real fica em
calculator-backend/ e ja implementa POST /api/v1/calculate, /healthz e /readyz.

Leia por completo: doc.md, instructions.md, PROMPTS-BACKEND.md,
.github/skills/frontend-developer-skill/SKILL.md e o README.md atual.

Task:
1. Resuma em no maximo 10 linhas o que o frontend precisa entregar.
2. Confirme Node/npm, React, React DOM, TypeScript, Vite e oxlint.
3. Inspecione src/ e liste o que sera substituido ou removido do scaffold do Vite.
4. Apresente a arvore final planejada para calculator-frontend/, com uma linha de responsabilidade por arquivo.
5. Confirme que PROMPTS.md existe na raiz e adicione apenas um registro indicando que o roteiro
   de prompts frontend esta sendo iniciado.

Behavior to preserve:
Nao escreva codigo de negocio. Nao altere App.tsx, App.css, index.css, package.json ou vite.config.ts.
A unica alteracao permitida neste passo e PROMPTS.md. Sem dependencias externas ainda.

Definition of done:
Resumo, versoes confirmadas, inventario do scaffold e arvore final apresentados;
PROMPTS.md atualizado com o marco deste prompt; o agente parou e pediu minha aprovacao via ask_user.
```

**Checklist do avaliador:** a arvore separa API, tipos, hook, componentes e testes? Nenhum codigo foi alterado?

---

## Prompt 1 - Tooling de testes e scripts

```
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

**Checklist do avaliador:** Vitest e Testing Library foram instalados pelo npm? Os scripts funcionam no PowerShell?
O teste inicial passa sem instancias reais do backend?

---

## Prompt 2 - Contrato tipado da API

```
/frontend-developer

Context:
Passo 4.1 do frontend. Vitest e Testing Library ja existem. Antes da interface, crie uma camada API tipada
e testavel em calculator-frontend/src/api/. Nao chame a API diretamente dos componentes.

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

**Checklist do avaliador:** o body JSON enviado esta correto? Erros 400 sao separados de falhas de rede?
A URL usa /api localmente e permite VITE_API_URL?

---

## Prompt 3.1 - Reducer puro da calculadora

```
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

**Checklist do avaliador:** o reducer e puro? Nao existe calculo ou regra de dominio duplicando a API?
A maquina ignora entradas durante loading e suporta operacao encadeada?

---

## Prompt 3.2 - Hook useCalculator integrado ao API client

```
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

**Checklist do avaliador:** 7 × 6 e 1 ÷ 0 passam? Loading nunca fica preso? Duplo submit gera uma unica chamada?

---

## Prompt 4 - Componentes visuais acessiveis

```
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

**Checklist do avaliador:** 7 × 6 = e 1 ÷ 0 aparecem corretamente? Keyboard, live region e labels existem?
O layout usa toques >= 44px e funciona em larguras mobile/desktop?

---

## Prompt 5 - Integracao end-to-end local

```
/frontend-developer

Context:
Passos 6 do instructions.md. API client, maquina de estado e UI estao aprovados. Agora verifique o sistema
integrado em Windows/PowerShell com backend e frontend rodando simultaneamente.

Task:
1. Garanta que o backend possa ser iniciado em calculator-backend na porta 8080.
2. Garanta que o frontend use o proxy /api ou VITE_API_URL de forma configuravel.
3. Ajuste CORS apenas se necessario; prefira o proxy em desenvolvimento.
4. Execute manualmente no navegador desktop/mobile:
   add, subtract, multiply, divide, power, sqrt, percentage, division por zero e entrada invalida.
5. Confirme que cada UI action gera request, response e request_id coerentes no backend.
6. Teste cancelamento ou request duplicated ao clicar duas vezes.
7. Capture evidencias suficientes: URL, status, corpo request/response e observacao de UI.

Behavior to preserve:
Nao altere o contrato HTTP do backend.
Nao use dados falsos na interface. Falha de rede deve ficar visivel e recuperavel.
Corrija apenas o necessario para integracao.
Atualize PROMPTS.md com este prompt.

Definition of done:
Backend e frontend iniciam e conversam pela API;
todos os casos principais retornam o resultado ou erro esperado;
proxy/VITE_API_URL funcionando;
browser devtools e logs do backend confirmados;
nenhuma falha de CORS no uso esperado;
o agente pediu minha aprovacao via ask_user.
```

**Checklist do avaliador:** o fluxo do navegador coincide com o contrato real? Uma divisaao por zero mostra o erro da API?
Os logs mostram request_id por acao?

---

## Prompt 6 - Docker do frontend (opcional)

```
/frontend-developer

Context:
Passo 7 do instructions.md e opcional no desafio. O frontend pode ser servido por nginx em producao,
com proxy /api para o backend no docker-compose.

Task:
1. Crie calculator-frontend/Dockerfile multi-stage:
   build Node -> nginx:alpine ou imagem oficial adequada.
2. Configure build-time VITE_API_URL=/api.
3. Crie nginx.conf com arquivos estaticos SPA e proxy /api/ para backend:8080.
4. Crie .dockerignore em calculator-frontend.
5. Adicione ao README apenas apos validacao.
6. Se Docker estiver disponivel, construa e execute junto com o backend.
   Mostre healthz e POST add pelo endereco do frontend.
7. Se Docker nao estiver disponivel ou o daemon estiver parado, diga claramente e nao declare validado.
8. Atualize PROMPTS.md com este prompt.

Behavior to preserve:
Nao altere o backend para acomodar nginx salvo ajuste estritamente necessario.
Nao coloque secrets na imagem.
SPA fallback deve servir index.html apenas para rotas de aplicacao.
No proxy, preserve o prefixo /api se o backend espera /api/v1/calculate.

Definition of done:
Dockerfile, nginx.conf e .dockerignore existem;
se executado, `docker build` e a requisicao pelo frontend passam;
logs do nginx/backend sao saudaveis;
o agente pediu minha aprovacao via ask_user.
```

**Checklist do avaliador:** Docker foi realmente executado? /api chega ao backend?
A pagina SPA funciona em refresh em uma rota do frontend?

---

## Prompt 7 - Documentacao e README do frontend

```
/frontend-developer

Context:
Passo 8 do instructions.md. Backend e frontend ja estao implementados. Escreva a secao do frontend
no README.md sem apagar a secao existente do backend.

Task:
Documente:
1. Requisitos Node/npm e versoes utilizadas.
2. npm install, npm run dev, npm run build, npm run preview.
3. npm test -- --run, npm run test:coverage e npm run lint.
4. Configuracao VITE_API_URL e proxy Vite.
5. Contrato usado: request e sucesso/erro de exemplo.
6. Operacoes suportadas e a definicao de porcentagem.
7. Estrutura src/api, src/hooks, src/types e src/components, com testes (*.test.ts/tsx) ao lado dos arquivos testados,
   e CSS Modules por componente.
8. Decisoes de design:
   - backend como fonte dos resultados
   - reducer/hook para estado
   - fetch nativo tipado
   - props e componentes testaveis
   - CSS responsivo/mobile-first
   - acessibilidade e keyboard support
9. Como executar backend + frontend juntos no PowerShell.
10. Como executar via Docker, se validado.

Behavior to preserve:
Nao invente comportamento nao verificado.
Nao remova exemplos/referencias do backend ja documentados.
Nao altere codigo nesta etapa.
Atualize PROMPTS.md com este prompt.

Definition of done:
README contem todas as secaoes do frontend;
comandos executados funcionam conforme descritos;
decisoes de porcentagem, sqrt e float64 foram explicadas sem contradizer o backend;
o agente pediu minha aprovacao via ask_user.
```

**Checklist do avaliador:** um leitor consegue instalar e iniciar frontend/backend?
Os comandos README foram executados? As chamadas de API e a definicao de porcentagem estao corretas?

---

## Prompt 8 - Revisao final de hardening do frontend

```
/frontend-developer

Context:
Frontend funcional, integrado e documentado. Execute uma revisao adversarial contra UX, acessibilidade,
performance, testes e tipos antes da entrega final.

Task:
1. Revise src/ por responsividade, semantica, teclado, estados loading/error/success e races.
2. Evite double submit, setState apos unmount, stale closures e effects sem cleanup.
3. Confirme que nao ha calculo duplicado no frontend.
4. Confirme que o timeout/cancelamento nao deixa estado loading preso.
5. Configure em vite.config.ts (test.coverage.thresholds) um gate de cobertura minimo de 85% para
   lines, functions, branches e statements, de modo que npm run test:coverage FALHE (exit code != 0)
   abaixo disso. Prove o gate: mostre uma execucao verde e explique como ele falha. Mantenha um
   script (ex.: check) que encadeie lint, build e test:coverage.
   Execute npm run lint, npm run build, npm test -- --run e npm run test:coverage.
6. Gere ou reporte cobertura por arquivo; corrija lacunas relevantes sem testes artificiais.
7. Rode auditoria manual de acessibilidade com teclado e contraste; use Lighthouse/axe somente se disponivel.
8. Verifique o bundle gerado: sem dependencias pesadas inesperadas e sem assets nao utilizados obvios.
9. Faça uma prova visual em aproximadamente 1440 px e 390 px.
10. Entregue lista de achados (severidade, arquivo, correcao aplicada) e o gate final.

Behavior to preserve:
Nao adicione features fora do escopo.
Nao afrouxe testes nem lint. Todo threshold de coverage criado aqui nao pode ser reduzido depois.
Nao altere o contrato da API.
Atualize PROMPTS.md com este prompt.

Definition of done:
Todos os gates verdes e reproduziveis;
cobertura global >= 85% imposta por threshold no vite.config.ts (test:coverage falha abaixo disso);
flow desktop/mobile e teclado verificados;
nenhum erro obvio de a11y/UX;
o agente pediu minha aprovacao final via ask_user.
```

**Checklist do avaliador:** os gates passam no seu terminal? O fluxo principal funciona por clique e teclado?
A cobertura nao foi inflada com testes triviais?

---

## Ordem resumida

| Prompt | Entrega | Passo de instructions.md |
|--------|---------|--------------------------|
| 0 | Contexto, arvore e registro inicial | 4 inicio |
| 1 | Vitest, Testing Library, jsdom e cobertura | 4.1 |
| 2 | API client tipado e proxy | 4.2–4.5 |
| 3.1 | Reducer puro da calculadora | 4.2 |
| 3.2 | Hook useCalculator + API client | 4.3 |
| 4 | Interface responsiva e acessivel | 5 |
| 5 | Integracao backend/frontend | 6 |
| 6 | Docker do frontend | 7 (opcional) |
| 7 | README do frontend | 8 |
| 8 | Revisao final/hardening | 9 |

## Metas de cobertura e qualidade

- Frontend: cobertura global >= 85% no gate final, imposto por threshold (falha abaixo disso).
- Decisoes de negocio (divisao por zero, sqrt negativo etc.) ficam sempre no backend.
- API client: 200, 400, network error, payload invalido e timeout/cancelamento.
- Hook/reducer: >= 85%, fluxos 7 × 6, 1 ÷ 0, clear/backspace, sign, decimal, chained operations,
  unary operations e loading.
- Build, lint e testes devem passar no Windows/PowerShell.
- Sem dependencia de execucao em Docker para os gates locais.

## Criterios de aceite do frontend

- [ ] React + TypeScript em `calculator-frontend/`
- [ ] Todas as operacoes exigidas chamam `POST /api/v1/calculate`
- [ ] Porcentagem usa `a% de b` conforme backend
- [ ] Raiz quadrada unary usa apenas `a`
- [ ] Display mostra loading, sucesso e erro
- [ ] Tema claro/escuro e layout responsivo
- [ ] Digitos, operadores, clear, backspace, sign, equals e teclado
- [ ] Testes Vitest/Testing Library e cobertura
- [ ] Lint/build/test verdes
- [ ] API integrada com proxy ou `VITE_API_URL`
- [ ] README atualizado sem remover a documentacao do backend
- [ ] `PROMPTS.md` registra os prompts usados
- [ ] Frontend Docker somente se Docker e daemon estiverem validados
