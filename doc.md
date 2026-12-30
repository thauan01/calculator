# Desafio de Código: Calculadora Full-Stack

## Objetivo

Construir uma aplicação de calculadora full-stack com **frontend em React** e um **microserviço backend**. O frontend consome a API do backend para executar operações aritméticas básicas e avançadas.

Foco: design limpo, código de fácil manutenção e arquitetura testável.

## Requisitos

### Funcionais

**Operações**
- Adição, Subtração, Multiplicação, Divisão
- *Opcional:* Exponenciação, Raiz Quadrada, Porcentagem

**Frontend (React)**
- Interface intuitiva para entrada de dados e exibição de resultados
- Validação de entrada e tratamento de erros
- Design responsivo (suporte básico a mobile)

**Backend (REST API)**
- Expor endpoints para as operações da calculadora
- Validar entradas e tratar casos extremos (divisão por zero, dados inválidos)
- Retornar resultados em JSON

### Não funcionais

- Código limpo, legível e idiomático (frontend e backend)
- Testes unitários cobrindo as funcionalidades principais das duas camadas
- Documentação: instruções de setup, uso da API e justificativa de design
- *Opcional:* Dockerfile para deploy full-stack

## Restrições

| Camada   | Tecnologia                |
|----------|---------------------------|
| Frontend | React (TypeScript preferido) |
| Backend  | Go preferido              |

## Entregáveis

- [ ] Repositório Git com código de frontend e backend
- [ ] README com instruções de setup, exemplos de API e decisões de design
- [ ] Testes unitários e relatório de cobertura
- [ ] *Opcional:* Dockerfile para rodar frontend + backend juntos

## Instruções

- Use qualquer ferramenta de IA que desejar.
- Dedique ~2–4 horas. Priorize correção, clareza e manutenibilidade em vez de funcionalidades extras.
- Publique a solução no GitHub, GitLab ou similar.
- Compartilhe o link do repositório para avaliação.
- Compartilhe os prompts utilizados.

### O README deve incluir

1. Instruções de setup
2. Como executar frontend e backend
3. Exemplos de chamadas à API (se usar REST)
4. Decisões de design ou premissas
