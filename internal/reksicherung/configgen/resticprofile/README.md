# resticprofile configuration generator

Renders resticprofile v1 YAML from the shared backup-as-code contract in
`internal/reksicherung/configgen/input` (`I-CONFIGGEN`).

Use `input.Decode` / `input.Input.Validate`, then `ValidateForProvider` /
`Generate` for deterministic YAML plus a runtime binding manifest.

Supported subset (v1):

- Simple and enhanced schedules with forget retention and healthcheck hooks
- S3 / MinIO repositories (`repositoryURL` helper is isolated for future
  storage backends)
- Azure Blob via `azure:<container>:/<path>` with exactly one of
  `account_key_ref` → `AZURE_ACCOUNT_KEY` or `account_sas_ref` →
  `AZURE_ACCOUNT_SAS`
- File archive sources (`archive.includes` / `excludes`); POSIX or Windows
  drive-letter paths
- Optional `databases[]` for `type: mssql`:
  - `format: bacpac` (default) → sqlpackage Export → `<dump_dir>\<database>.bacpac`
  - `format: bak` → Backup-SqlDatabase; `compress: true` → 7z zip `.bak.zip`
  - Optional `dump_dir` (Windows absolute); default `C:\restic\temp\<project>`
  - Synthesized dump/cleanup hooks run first, then operator `hooks`
  - Artifacts are prepended to `archive.includes` (databases-only inputs OK)
  - `username_ref`/`password_ref` are interpolated for bacpac; for bak they
    are required by the schema but not passed to Backup-SqlDatabase
  - `postgresql` / `mysql` dump synthesis is not implemented (fail closed)
- Optional `hooks.run_before` / `hooks.run_after` (legacy util/configgen parity):
  - Windows → pure PowerShell `<project>-backup.ps1` / `<project>-cleanup.ps1`
    (+ `.unsafe.ps1`); profile calls `powershell -File C:\restic\config\…`
  - Embed `openbao://…#key` in hook strings → `$env:REKSICHERUNG_*` in safe
    scripts, substituted in unsafe
  - POSIX hooks stay inline
  - Always emits `exclude` (possibly `[]`), `check-before: false`,
    `schedule-permission: system`, `schedule-log: logs/<profile>-restic-*.log`
- Repository password via `encryption.password_ref` → `RESTIC_PASSWORD` binding

Rejected: web, sftp, azure service principal refs,
`archive.compress_type`, openssl `encryption.salt` / `encryption.base64`,
postgres/mysql in `databases[]`, missing archive-or-databases or password.

This package never resolves secret references, writes files, or emits deploy
scripts.
