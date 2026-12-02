# Reksicherung high-level MCP

`reksicherung-mcp` is the Reksicherung MCP that ships **Skills over MCP**
(SEP-2640) together with the high-level `restore_check` tool surface.

Provider MCP binaries (`reksicherung-mcp-gobackup`, `…-restic`, `…-sqlserver*`,
`…-mysql*`) do **not** publish skills. Agents should attach this server for
workflow instructions, then use provider MCPs for discover/stage/restore/inspect.

## Skills over MCP

At build time, `go generate ./internal/reksicherung/mcp/skills` copies
`.agents/skills/` into an embeddable tree. Top-level packages with `SKILL.md`
are listed via `skills/list` / `skills/get`; files are served as
`skill://<name>/…` resources.

Nested `templates/skills/*/SKILL.md` (under airon-onboard) are supporting files
of that package, not separate catalog entries.

Extension capability: `io.modelcontextprotocol/skills` (`directoryRead: false`
for now). Official go-sdk helpers are not released yet; this binary implements
the Final SEP-2640 surface with `AddReceivingCustomMethod` + Resources.

After changing `.agents/skills`, regenerate before commit:

```bash
go generate ./internal/reksicherung/mcp/skills
go test ./internal/reksicherung/mcp/skills/... ./cmd/reksicherung-mcp/...
```

## Tool: `restore_check`

Registered from `internal/reksicherung/mcp/reksicherung`. Without a wired durable
`Service`, calls fail closed (`restore check service unavailable`). Prefer the
`reksicherung-restore-check` skill and provider MCP tools until durable
orchestration is configured.

## Run

```bash
go build -o ./bin/reksicherung-mcp ./cmd/reksicherung-mcp
```

Stdio newline-delimited JSON-RPC; no listen port. Frame size capped at 64 KiB.
