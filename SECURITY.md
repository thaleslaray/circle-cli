# Segurança

## Como avisar de uma falha

**Não abra issue pública.** Use o botão **Report a vulnerability**, na aba [Security](https://github.com/thaleslaray/circle-cli/security) deste repositório. A mensagem chega só para o mantenedor. Se o botão não aparecer, abra uma issue pedindo um canal privado, sem dar detalhes da falha.

Diga o que acontece, como reproduzir e qual versão você usa. **Nunca mande senha, chave ou dado de outra pessoa.**

## O que conta como falha

- O token da Circle aparecer em log, saída ou arquivo fora da pasta de credenciais
- O MCP por HTTP aceitar pedido sem o token fora do computador local, ou vindo de uma página web
- Uma operação que apaga ou altera em massa rodar quando foi pedido `--dry-run`

## O que não conta

- Quem já tem acesso à sua conta no computador ler os arquivos de credencial
- Falha da própria Circle

## Versões cobertas

Só a [versão mais recente](https://github.com/thaleslaray/circle-cli/releases/latest).
