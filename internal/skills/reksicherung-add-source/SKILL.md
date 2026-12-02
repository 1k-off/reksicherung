---
name: reksicherung-add-source
description: >-
  Add one database/backup source to the thin catalog and OpenBao sources KV
  without putting storage credentials in compose .env. Use when registering a
  new source_id before restore-check.
---

# Reksicherung add-source

Add one database/backup source without editing compose `.env` storage keys.

## Inputs

- Existing `I-CATALOG`
- New `I-OPENBAO-SOURCE` at `secret/reksicherung/sources/<id>`
- Schemas: `backup-catalog.v1alpha2`, `openbao-source`

## Steps

1. Choose `id` matching `^[a-z0-9][a-z0-9-]{0,126}$`.
2. Append catalog entry (provider, database, selection, cleanup; restic needs
   `backupPath`). Do **not** add `storage` or credential fields.
3. `bao kv put secret/reksicherung/sources/<id> ...` with required fields for
   the provider (`docs/schemas/openbao-source-kv.md`). Always set
   `STORAGE_TYPE=s3` or `STORAGE_TYPE=azure` (required; no default).
4. `reksicherung validate -config <catalog>`
5. `reksicherung catalog -config <catalog>` → refresh inventory for the next run.
6. Optional: dry-run restore-check for that `source_id` only.

## Prerequisites / related

- Stack: `examples/compose/RUNBOOK.md` or `docs/getting-started.md`
- Optional provider configs: `reksicherung-configgen` only if you need new
  GoBackup/resticprofile YAML (`I-CONFIGGEN`)
- After register: `docs/mcp-clients.md` + `reksicherung-restore-check`, then
  `reksicherung-schedule-verify`
- Journey map: `reksicherung-index`

## Fail closed

- Invalid fixture style (`fixtures/invalid/catalog.with-storage.yaml`) must be
  rejected by validate.
- Missing OpenBao keys for the provider → MCP tools fail; do not invent PASS.
