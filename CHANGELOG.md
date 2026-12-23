# Changelog

Formato [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/), versões [SemVer](https://semver.org/lang/pt-BR/).

## 1.0.0 (23/12/2026)
- **Segurança:** o MCP por HTTP escuta só em `127.0.0.1` por padrão e exige `CIRCLE_MCP_HTTP_TOKEN` para outro endereço. Quem usava `--transport http` esperando acesso pela rede precisa definir o token e o `--addr`.
- **Primeira versão:** CLI e servidor MCP para a Admin API V2 da Circle, com cópia local em SQLite e skill para o Claude Code.
