# Caminhos e variáveis de ambiente

This CLI separates local files into four path kinds:

| Kind | Contents |
|------|----------|
| `config` | User-editable settings such as `config.toml` and saved profiles |
| `data` | Durable local data: `credentials.toml`, `data.db`, cookies, browser-session proof files, and other auth sidecars |
| `state` | Runtime state such as persisted queries, jobs, and `teach.log` |
| `cache` | Regenerable HTTP/cache files |

Each kind resolves independently. The ladder is:

1. Per-kind env var: `CIRCLE_CONFIG_DIR`, `CIRCLE_DATA_DIR`, `CIRCLE_STATE_DIR`, or `CIRCLE_CACHE_DIR`
2. `--home <dir>` for this invocation
3. `CIRCLE_HOME` for a flat relocated root
4. XDG env vars: `XDG_CONFIG_HOME`, `XDG_DATA_HOME`, `XDG_STATE_HOME`, `XDG_CACHE_HOME`
5. Platform defaults matching existing installs

For containers and agent sandboxes, prefer a single relocated root:

```bash
export CIRCLE_HOME=/srv/circle
circle-cli doctor
```

Under `CIRCLE_HOME=/srv/circle`, the four dirs resolve to `/srv/circle/config`, `/srv/circle/data`, `/srv/circle/state`, and `/srv/circle/cache`.

MCP servers do not receive CLI flags from the host. Put relocation in the host `env` block:

```json
{
  "mcpServers": {
    "circle": {
      "command": "circle-cli-mcp",
      "env": {
        "CIRCLE_HOME": "/srv/circle"
      }
    }
  }
}
```

Precedence matters in fleets: an ambient per-kind variable such as `CIRCLE_DATA_DIR` overrides an explicit `--home` for that kind. Use `CIRCLE_HOME` or the per-kind variables for durable fleet relocation; treat `--home` as the weaker per-invocation lever.

Relocation is one-way. Unsetting `CIRCLE_HOME` does not move files back to platform defaults, and `doctor` cannot find credentials left under a former root. Move the files manually before unsetting relocation variables.

Existing installs keep working because the platform-default rung matches the legacy layout. On the first auth write, stored secrets leave `config.toml` and are consolidated into `credentials.toml` under the data directory. Run `circle-cli doctor --fail-on warn` to check path and credential-location warnings in automation.
