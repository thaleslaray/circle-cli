<div align="center">

# Circle CLI

**Comando de terminal e servidor MCP para quem administra uma comunidade na Circle e quer consultar e operar membros, posts e cursos sem sair do computador.**

[![versão 1.0.0](https://img.shields.io/badge/vers%C3%A3o-1.0.0-blue)](CHANGELOG.md)
[![Go ≥1.26](https://img.shields.io/badge/Go-%E2%89%A51.26-00ADD8)](https://go.dev)
[![Claude Code skill e MCP](https://img.shields.io/badge/Claude%20Code-skill%20e%20MCP-d97757)](#instalar-com-um-prompt)
[![licença Apache-2.0](https://img.shields.io/badge/licen%C3%A7a-Apache--2.0-green)](LICENSE)

<img src="docs/fluxo.svg" alt="Seu pedido passa pelo circle-cli, que fala com a sua comunidade na Circle e guarda uma cópia local" width="760">

</div>

<details>
<summary>Sumário</summary>

- [Por que usar](#por-que-usar)
- [Aviso de risco](#aviso-de-risco)
- [Instalar com um prompt](#instalar-com-um-prompt)
- [Uso](#uso)
- [Modos de uso](#modos-de-uso)
- [Servidor MCP por HTTP](#servidor-mcp-por-http)
- [Onde ficam os dados](#onde-ficam-os-dados)
- [Como é testado](#como-é-testado)
- [Instalação manual](#instalação-manual)
- [Estrutura do repositório](#estrutura-do-repositório)
- [Problemas comuns](#problemas-comuns)
- [Limites conhecidos](#limites-conhecidos)
- [Créditos](#créditos)
- [Contribuindo](#contribuindo)
- [Licença](#licença)

</details>

## Por que usar

Depois de sincronizar uma vez, buscas, auditorias e relatórios rodam na cópia local e não gastam a cota mensal da API da Circle (a Circle também cobra leituras repetidas e falhas).

- Cópia local em SQLite, com busca por texto sem internet.
- Operações em massa com `--dry-run`, para ver o que muda antes de mudar.
- O mesmo conjunto de operações no terminal, como skill do Claude Code e como servidor MCP.

## Aviso de risco

> [!WARNING]
> O token da Admin API dá poder de administrador sobre a comunidade: apagar, banir e alterar em massa. Quem tiver o token, ou alcançar o servidor MCP, age como você. A cópia local guarda dados dos seus membros no seu computador.

## Instalar com um prompt

Abra o **Claude Desktop** na aba **Code** (ou o Claude Code no terminal), cole o texto abaixo e envie:

```text
Instale o circle-cli seguindo o guia
https://raw.githubusercontent.com/thaleslaray/circle-cli/main/INSTALL.md
Leia o guia inteiro antes de rodar qualquer comando e me diga o que vai fazer.
```

> [!NOTE]
> Precisa de Go 1.26 ou mais novo e de uma comunidade Circle com acesso à Admin API (plano Business ou superior).

## Uso

```text
Liste os membros da minha comunidade na Circle.
```

```text
Sincronize a comunidade e ache quem não posta nem comenta há 90 dias.
```

```text
Mostre o que mudaria se eu colocasse quem tem a etiqueta "trial" no espaço "VIP Lounge", sem aplicar.
```

No terminal:

```bash
circle-cli community list --json
circle-cli sync --resources community-members,spaces,posts,comments
circle-cli search "founder" --json
circle-cli resolve "vip lounge" --type space --json
circle-cli audit members --missing bio --not-in-any-space --json
circle-cli audit duplicates --by email --json
circle-cli inactive --days 90 --json
circle-cli bulk --filter "tag:trial" --add-to-space "VIP Lounge" --dry-run
circle-cli digest --since 24h --json
circle-cli analytics engagement --by space --top 20 --json
circle-cli export-all --format csv --out ./backup
circle-cli lesson add --course "Onboarding" --section "Week 1" --title "Intro" --file intro.md --dry-run
```

A lista completa de comandos, formatos de saída e opções está em [docs/referencia/comandos.md](docs/referencia/comandos.md).

## Modos de uso

| | Terminal | Skill | MCP local (stdio) | MCP por HTTP |
|---|---|---|---|---|
| Roda onde | seu terminal | Claude Code | Claude Desktop e outros clientes | um servidor |
| Melhor para | scripts | pedir em português | cliente sem terminal | agente remoto |
| Precisa de | token da Circle | token e o comando instalado | token | token da Circle e, fora do computador local, um token do servidor |

## Servidor MCP por HTTP

Por padrão ele escuta só no próprio computador:

```bash
circle-cli-mcp --transport http            # 127.0.0.1:7777, caminho /mcp
```

Para escutar em outro endereço é obrigatório definir `CIRCLE_MCP_HTTP_TOKEN` (32 caracteres ou mais), e o cliente envia `Authorization: Bearer <token>`:

```bash
export CIRCLE_MCP_HTTP_TOKEN="$(openssl rand -hex 32)"
circle-cli-mcp --transport http --addr 0.0.0.0:7777
```

> [!IMPORTANT]
> O servidor não faz HTTPS. Para acesso pela rede, coloque na frente um proxy ou túnel com HTTPS. Quem usava o antigo `:7777` (todas as interfaces) precisa agora do token.

## Onde ficam os dados

Configuração, credenciais, banco local e cache ficam em pastas do seu usuário. Rode `circle-cli doctor` para ver quais são. Detalhes e variáveis como `CIRCLE_HOME` em [docs/referencia/caminhos.md](docs/referencia/caminhos.md).

| Variável | Para quê |
|---|---|
| `CIRCLE_API_TOKEN` | token da Admin API V2 (obrigatório) |
| `CIRCLE_DEFAULT_HOST` | endereço da API, se for outro |
| `CIRCLE_MCP_HTTP_TOKEN` | token exigido pelo MCP por HTTP |

## Como é testado

| Teste | O que prova |
|---|---|
| `go test ./...` | Comandos de auditoria, operações em massa, cópia local, cliente HTTP e ferramentas MCP, sem falar com a Circle de verdade |
| `cmd/circle-cli-mcp/http_test.go` | O MCP por HTTP só abre para fora com token e recusa páginas web chamando o endereço local |

## Instalação manual

1. Instale os dois programas:

```bash
go install github.com/thaleslaray/circle-cli/cmd/circle-cli@latest
go install github.com/thaleslaray/circle-cli/cmd/circle-cli-mcp@latest
```

2. Crie o token em **Settings > Developers > Tokens** na sua comunidade e defina `CIRCLE_API_TOKEN`.
3. Para a skill: `mkdir -p ~/.claude/skills/circle-cli && curl -fsSL https://raw.githubusercontent.com/thaleslaray/circle-cli/main/SKILL.md -o ~/.claude/skills/circle-cli/SKILL.md`. Para o Claude Desktop, adicione ao `claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "circle": {
      "command": "circle-cli-mcp",
      "env": { "CIRCLE_API_TOKEN": "<seu-token>" }
    }
  }
}
```

## Estrutura do repositório

```text
cmd/                 os dois programas: circle-cli e circle-cli-mcp
internal/            comandos, cliente da API, cópia local e ferramentas MCP
docs/referencia/     lista de comandos e caminhos
SKILL.md             instruções da skill
spec.yaml            descrição da API usada para gerar o código
INSTALL.md           guia que o agente segue no "Instalar com um prompt"
```

## Problemas comuns

- **Erro de autenticação (saída 4):** rode `circle-cli doctor` e confirme que o token é da Admin API V2 e que o admin que o criou ainda é admin.
- **429:** a Circle limita a 2000 pedidos por 5 minutos por IP. Sincronize uma vez e consulte a cópia local.
- **Não encontrado (saída 3):** confira o ID, ou use `circle-cli resolve "<nome>" --type space`.

Códigos de saída: `0` ok, `2` uso, `3` não encontrado, `4` autenticação, `5` erro da API, `7` limite, `10` configuração.

## Limites conhecidos

- Webhooks e automações da Circle não são expostos pela Admin API.
- Não age em nome de um membro (isso é a Headless API).
- A cópia local fica desatualizada até a próxima sincronização.
- Não há binários prontos na release: a instalação é pelo Go.
- O código foi gerado pelo CLI Printing Press; gerar de novo pode desfazer mudanças feitas à mão, inclusive a proteção do MCP por HTTP em `cmd/circle-cli-mcp/main.go`.

## Créditos

Gerado com o [CLI Printing Press](https://github.com/mvanhorn/cli-printing-press). Projetos estudados: [circle-so-api-php-sdk](https://github.com/adrosoftware/circle-so-api-php-sdk), [CirclePy](https://github.com/atomimus/CirclePy), [circleso-go](https://github.com/miguelbemartin/circleso-go), [circle-mcp](https://github.com/DeepakChander/circle-mcp), [circle-so](https://github.com/boiyelove/circle-so) e [circle-so-python-sdk](https://github.com/boiyelove/circle-so-python-sdk).

## Contribuindo

Veja [CONTRIBUTING.md](CONTRIBUTING.md). Mudanças estão em [CHANGELOG.md](CHANGELOG.md). Para avisar de uma falha de segurança, veja [SECURITY.md](SECURITY.md).

## Licença

[Apache 2.0](LICENSE), thaleslaray e colaboradores (veja [NOTICE](NOTICE)).
