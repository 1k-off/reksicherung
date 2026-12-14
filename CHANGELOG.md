# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.8.0] - 2026-12-14

### Added

- I-CONFIGGEN required fields `provider` (`gobackup` \| `resticprofile`) and
  `source_id` (flat `[a-z0-9]+(-[a-z0-9]+)*`, max 63). Schema, Validate,
  examples, and fixtures updated. Validate fail-closes when
  `openbao://…/sources/<id>#…` disagrees with `source_id`.
- Public `configgen.Result` echoes `Provider` and `SourceID`.

### Changed

- **Breaking:** `configgen.Generate` / `GenerateBytes` no longer take a
  `Provider` argument — format comes from YAML.
- **Breaking:** CLI `reksicherung configgen` drops `-provider`
  (`-in` / `-out` / optional `-bindings` only).

### Migration

1. Add `provider` and `source_id` to every I-CONFIGGEN YAML (remove reliance on
   comment headers).
2. Align `openbao://…/sources/<id>#…` refs with `source_id`.
3. Callers: `GenerateBytes(data)` (no provider arg); bump module to `v0.8.0`.
4. CLI scripts: drop `-provider …`.

## [0.7.0] - 2026-12-14

### Added

- Public Go library package `github.com/1k-off/reksicherung/configgen`:
  `Generate` / `GenerateBytes` (safe, no network) and opt-in `ResolveUnsafe`
  via a caller-supplied `Resolver`. Callers own all file I/O.

### Changed

- `reksicherung configgen` CLI renders through the public `configgen` facade
  (behavior unchanged: still requires OpenBao env for unsafe output).

## [0.6.1] - 2026-12-14

### Security

- Bump `github.com/klauspost/compress` to `v1.20.2` (CVE-2026-116591 / GHSA-fpmh-frq8-7rj8).

## [0.6.0] - 2026-12-14

### Added

- GoBackup configgen Azure SAS auth: `storage.account_sas_ref` renders GoBackup
  `sas` with `$REKSICHERUNG_STORAGE_ACCOUNT_SAS` bindings (alongside existing
  service principal refs; account key remains rejected).
- Example and schema fixture `gobackup-mssql-azure-sas` / `configgen.gobackup-azure-sas`.
- Project `CHANGELOG.md` (Keep a Changelog) covering releases since `0.1.0`.

### Changed

- resticprofile MSSQL dump hooks create the staging directory before
  `sqlpackage` / `Backup-SqlDatabase`, and bacpac exports check exit code plus
  artifact presence.

### Fixed

- GoBackup configgen emits snake_case `trust_server_certificate` for GoBackup v3
  (was camelCase).

## [0.5.1] - 2026-12-02

### Fixed

- Keep `ambiguous_archive` tool payloads under go-sdk v1.9 `IsError` so clients
  still receive structured member choices.

## [0.5.0] - 2026-12-02

### Added

- `reksicherung-mcp` — Skills over MCP (embedded from `internal/skills`) plus
  `restore_check` surface.
- Single skills source under `internal/skills` with embed for MCP packaging.

### Changed

- Renamed GoBackup archive member listing tool for broader artifact kinds
  (`gobackup_list_archive_members`).

## [0.4.0] - 2026-11-30

### Added

- Declarative MSSQL `databases[]` for resticprofile configgen (`format:
  bacpac|bak`, optional `compress`, optional `dump_dir`) with synthesized
  dump/cleanup hooks and artifacts prepended to `archive.includes`
  ([#7](https://github.com/1k-off/reksicherung/pull/7)).

### Fixed

- Allow MSSQL named-instance hosts with backslash in configgen input.
- Escape MSSQL database name in 7z failure throw messages.
- Make SQL credentials optional for mssql `bak` dumps where not required.

## [0.3.2] - 2026-11-23

### Changed

- Align resticprofile Windows hooks with legacy util/configgen scripts
  (PowerShell sidecars + schedule field parity).

## [0.3.1] - 2026-11-17

### Added

- Configgen dual output from `-out base.yml`: `base.safe.yml`
  (`$REKSICHERUNG_*` placeholders) and `base.unsafe.yml` (OpenBao-resolved,
  mode `0600`). Requires `REKSICHERUNG_OPENBAO_ADDR` +
  `REKSICHERUNG_OPENBAO_TOKEN` for the unsafe render.

## [0.3.0] - 2026-11-17

### Added

- Configgen hooks for GoBackup and resticprofile (`run_before` / `run_after`),
  with PowerShell sidecar scripts on Windows for resticprofile
  ([#6](https://github.com/1k-off/reksicherung/pull/6)).
- Windows drive-letter paths in `archive.includes`.
- `reksicherung openbao` CLI: `health`, `kv get|put|list`,
  `approle ensure|verify`.
- `examples/openbao-traefik/` — public OpenBao behind Traefik with Cloudflare
  DNS-01 TLS on a high port and optional disk auto-unseal.

## [0.2.0] - 2026-11-17

### Added

- MySQL logical-dump restore-check vertical slice for `database.type: mysql`
  (MCP restore/inspect, OpenBao `secret/reksicherung/mysql`, compose profile,
  skills/docs) ([#5](https://github.com/1k-off/reksicherung/pull/5)).
- MySQL MCP binaries (`reksicherung-mcp-mysql`,
  `reksicherung-mcp-mysql-restore`) in release archives and GHCR images.

## [0.1.0] - 2026-11-15

### Added

- First release: SQL Server restore-check path (`.bak` / `.bacpac`) via GoBackup
  and Restic MCP servers, catalog + OpenBao source contract, configgen for
  GoBackup/resticprofile, cleanup reconciler, skills, and compose examples
  (without MySQL).

### Security

- Restrict CI workflow token permissions
  ([#3](https://github.com/1k-off/reksicherung/pull/3)).

### Changed

- Dependency bumps for Go modules / AWS S3 SDK
  ([#2](https://github.com/1k-off/reksicherung/pull/2),
  [#4](https://github.com/1k-off/reksicherung/pull/4)).

[Unreleased]: https://github.com/1k-off/reksicherung/compare/v0.8.0...HEAD
[0.8.0]: https://github.com/1k-off/reksicherung/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/1k-off/reksicherung/compare/v0.6.1...v0.7.0
[0.6.1]: https://github.com/1k-off/reksicherung/compare/v0.6.0...v0.6.1
[0.6.0]: https://github.com/1k-off/reksicherung/compare/v0.5.1...v0.6.0
[0.5.1]: https://github.com/1k-off/reksicherung/compare/v0.5.0...v0.5.1
[0.5.0]: https://github.com/1k-off/reksicherung/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/1k-off/reksicherung/compare/v0.3.2...v0.4.0
[0.3.2]: https://github.com/1k-off/reksicherung/compare/v0.3.1...v0.3.2
[0.3.1]: https://github.com/1k-off/reksicherung/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/1k-off/reksicherung/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/1k-off/reksicherung/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/1k-off/reksicherung/releases/tag/v0.1.0
