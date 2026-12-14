---
name: reksicherung-configgen
description: >-
  Author I-CONFIGGEN YAML and render GoBackup or resticprofile configs with
  secret bindings. Use when creating or updating backup-as-code for S3/MinIO/
  Azure (including SAS) before registering a catalog source.
---

# Reksicherung configgen

Produce provider YAML from the shared backup-as-code contract. Does **not**
install agents on servers, resolve OpenBao secrets, or start containers.

**Skip this skill** when backups already exist — go straight to
`reksicherung-add-source` / `docs/getting-started.md`.

## Inputs

- `I-CONFIGGEN` — `docs/schemas/configgen-input.schema.json`
- **Operator examples:** [`examples/configgen/`](../../../examples/configgen/) (MSSQL S3/Azure, SFTP, enhanced, resticprofile MSSQL `databases[]` + Azure SAS)
- Schema fixtures: `docs/schemas/fixtures/valid/configgen.*.yaml`
- Public library: [`configgen/`](../../../configgen/README.md) (`Generate` / `ResolveUnsafe`)
- Package docs: `internal/reksicherung/configgen/{input,gobackup,resticprofile}/README.md`

## Required YAML fields

| Field | Rules |
| --- | --- |
| `provider` | `gobackup` or `resticprofile` (in YAML — not a CLI flag) |
| `source_id` | `^[a-z0-9]+(-[a-z0-9]+)*$`, max 63. Stable id for OpenBao `sources/<id>`, catalog, AppRole. Comments are not the contract. |

## Choose provider

| Target host backup tool | `provider` | Azure auth in input |
| --- | --- | --- |
| GoBackup | `gobackup` | exactly one of `account_sas_ref` or service principal refs (no account key) |
| restic + resticprofile | `resticprofile` | exactly one of `account_key_ref` or `account_sas_ref` |

S3/MinIO work for both. SFTP: gobackup only (resticprofile rejects).

## Steps

1. Draft YAML against `I-CONFIGGEN` (`additionalProperties: false`).
   - Set `provider` and `source_id` at the root.
   - Credentials only as `*_ref` (`openbao://…#key`).
   - Prefer `openbao://…/sources/<source_id>#…` for per-source storage refs
     (must match `source_id`).
   - For Azure isolation without N app registrations: prefer
     `account_sas_ref` + per-container SAS in OpenBao (gobackup and resticprofile).
2. Validate + render:

```bash
# Requires REKSICHERUNG_OPENBAO_ADDR + REKSICHERUNG_OPENBAO_TOKEN (unsafe render).
# Writes path/to/gobackup.safe.yml + path/to/gobackup.unsafe.yml
reksicherung configgen \
  -in examples/configgen/gobackup-mssql-s3.yaml \
  -out path/to/gobackup.yml \
  -bindings path/to/bindings.json

reksicherung configgen \
  -in examples/configgen/resticprofile-sqlbak-s3.yaml \
  -out path/to/restic.yml \
  -bindings path/to/bindings.json
```

3. Review outputs:
   - `*.safe.yml` — `$REKSICHERUNG_*` placeholders only
   - `*.unsafe.yml` — OpenBao-resolved secrets (mode `0600`; never commit)
4. Prefer deploying **safe** YAML. Wire `bindings.json` → OpenBao **at runtime**
   (token or AppRole → `kv get`). Use unsafe only for local/operator break-glass.
   Prefer `reksicherung openbao approle ensure -source-id <id>` then copy creds.
5. Ensure OpenBao already holds every referenced key (unsafe render fails closed).
6. Optional `hooks.run_before` / `run_after` for extra host steps (Windows
   drive-letter paths OK in `archive.includes`). resticprofile Windows:
   `<project>-backup.ps1` / `<project>-cleanup.ps1` (+ `.unsafe.ps1`). Embed
   `openbao://…#key` in hook strings for secrets. Deploy YAML + sidecars.
   resticprofile accepts `databases[]` for `type: mssql` (`format: bacpac|bak`,
   optional `compress` for bak, optional `dump_dir`). Auto dump hooks run
   before operator hooks. postgres/mysql dump is not implemented. GoBackup:
   bacpac only (rejects bak/compress/dump_dir).
7. Continue with `reksicherung-add-source` so restore-check can discover the
   same storage via the same `source_id`.

## Fail closed

- Missing/invalid `provider` or `source_id` → Validate error.
- `sources/<other_id>` in refs when `source_id` differs → Validate error.
- Plaintext credential fields in input → Decode must reject.
- Wrong Azure auth for provider (e.g. account key for gobackup, or SP for resticprofile) → stop.
- Do not invent OpenBao paths; refs must match real KV keys.
- Do not put resolved secrets (`*.unsafe.yml`) into git or skill transcripts.

## Next

- Register catalog + OpenBao: `reksicherung-add-source`
- Journey map: `reksicherung-index`
