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
