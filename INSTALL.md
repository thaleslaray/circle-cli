# Guia de instalação para o agente

Este arquivo é para o **agente de código** (Claude Code ou a aba Code do Claude Desktop) instalar o circle-cli no computador da pessoa. Se você é uma pessoa, a [instalação manual do README](https://github.com/thaleslaray/circle-cli/blob/main/README.md#instalação-manual) é mais simples.

O token da Circle dá poder de administrador sobre a comunidade.

## Regras (valem do começo ao fim)

1. **Antes do primeiro comando**, mande à pessoa esta mensagem e espere ela dizer que pode:
   > Vou instalar o circle-cli com o Go e copiar a skill para `~/.claude/skills/circle-cli`. Ele poderá agir como administrador da sua comunidade. Posso começar?
2. **Pare e pergunte** quando um comando pedir senha ou `sudo`, quando um destino já existir ou quando um comando falhar.
3. **Não use `sudo`.** Se o Go não estiver instalado, pare e explique como instalar em https://go.dev.
4. **Nunca peça o token na conversa** e não o escreva em arquivo do projeto.
5. Fale com a pessoa em português do Brasil, em frases curtas e sem jargão.

## O que este guia escreve

| Caminho | O que é |
|---|---|
| `$(go env GOPATH)/bin/circle-cli` e `circle-cli-mcp` | Os programas |
| `~/.claude/skills/circle-cli/SKILL.md` | A skill |

## Passo 1: programas

```bash
go version
go install github.com/thaleslaray/circle-cli/cmd/circle-cli@latest
go install github.com/thaleslaray/circle-cli/cmd/circle-cli-mcp@latest
"$(go env GOPATH)/bin/circle-cli" --version
```

## Passo 2: skill

```bash
test ! -e "$HOME/.claude/skills/circle-cli/SKILL.md" && mkdir -p "$HOME/.claude/skills/circle-cli" && curl -fsSL https://raw.githubusercontent.com/thaleslaray/circle-cli/main/SKILL.md -o "$HOME/.claude/skills/circle-cli/SKILL.md"
```

## Passo 3: dizer à pessoa o que fazer agora

> Crie um token em Settings > Developers > Tokens na sua comunidade e defina a variável CIRCLE_API_TOKEN no seu terminal. Depois rode `circle-cli doctor`.
