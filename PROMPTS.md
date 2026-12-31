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
