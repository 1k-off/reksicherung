# Shared configgen input (`I-CONFIGGEN`)

Canonical backup-as-code YAML consumed by `configgen/gobackup` and
`configgen/resticprofile`.

Required root fields:

- `provider` — `gobackup` | `resticprofile`
- `source_id` — `^[a-z0-9]+(-[a-z0-9]+)*$`, max 63; stable backup identity
  (OpenBao `sources/<source_id>`, catalog id, often Azure container). Validate
  fail-closes if any `openbao://…/sources/<id>#…` ref uses a different `<id>`.

Use `Decode` for strict YAML input, `Input.Validate` for shared checks, and
`NewBinder` / `Binder.Placeholder` when rendering provider configs. Credential
inputs must be `*_ref` values accepted by
`internal/reksicherung/secrets.ParseReference`. Generators never resolve
references or return secret values.

Machine-readable schema: `docs/schemas/configgen-input.schema.json`
(registry id `I-CONFIGGEN`). Operator templates: `examples/configgen/`.

Optional `hooks.run_before` / `hooks.run_after` (string or list) map to
provider pre/post commands. resticprofile on Windows emits pure PowerShell
`<project>-backup.ps1` / `<project>-cleanup.ps1` sidecars
(`powershell -File C:\restic\config\…` in the profile). Embed
`openbao://…#key` in hook strings for secret substitution.

`databases[]` is shared. Fields: `format` (`bacpac` default | `bak`),
optional `compress` (bak only), optional `dump_dir` (absolute path).
`username_ref` / `password_ref` are required for bacpac (and always for
GoBackup); omit them for mssql `format: bak` (Windows auth). `username_ref`
may be a secret reference or a literal SQL login (resticprofile bacpac
SourceUser / legacy hook parity); `password_ref` must stay a secret ref when
set. resticprofile synthesizes MSSQL dump/cleanup hooks (Windows staging;
default `C:\restic\temp\<project>`); postgres/mysql dump is not implemented.
GoBackup maps MSSQL bacpac only and rejects `bak`, `compress`, and `dump_dir`.
Operator-owned resticprofile dumps via hooks remain valid.

`archive.includes` / `excludes` accept POSIX absolute paths (`/…`) or Windows
drive-letter paths (`C:\…` / `C:/…`).

Each provider may reject fields it cannot map (`ValidateForProvider`). Storage
`type` is an extensible discriminator (`s3`, `minio`, `sftp`, `azure`); new
backends extend this package first, then each renderer.
