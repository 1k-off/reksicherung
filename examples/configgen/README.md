# Configgen examples (`I-CONFIGGEN`)

Fictional OpenBao refs and hostnames only. Copy a file, replace refs/paths with
your project values, then render.

Schema: [`docs/schemas/configgen-input.schema.json`](../../docs/schemas/configgen-input.schema.json)  
Skill: [`.agents/skills/reksicherung-configgen/SKILL.md`](../../.agents/skills/reksicherung-configgen/SKILL.md)  
Skip this folder if backups already exist — go to
[`docs/getting-started.md`](../../docs/getting-started.md).

Every example sets required root fields:

```yaml
provider: gobackup   # or resticprofile
source_id: demo-app  # stable id → OpenBao sources/<id>, catalog, often Azure container
```

Comments are not the contract. `# source_id: …` / `# -provider …` headers are
obsolete as machine input.

## Which example?

| File | `provider` | Storage | What it backs up |
| --- | --- | --- | --- |
| [`gobackup-mssql-s3.yaml`](gobackup-mssql-s3.yaml) | `gobackup` | S3 / MinIO | SQL Server via GoBackup mssql plugin (`.bacpac`) |
| [`gobackup-mysql-s3.yaml`](gobackup-mysql-s3.yaml) | `gobackup` | S3 / MinIO | MySQL via GoBackup mysql plugin (`port` defaults to 3306) |
| [`gobackup-mssql-azure-sp.yaml`](gobackup-mssql-azure-sp.yaml) | `gobackup` | Azure | Same, Azure **service principal** |
| [`gobackup-mssql-azure-sas.yaml`](gobackup-mssql-azure-sas.yaml) | `gobackup` | Azure | Same, Azure **SAS** (`account_sas_ref` → `sas`) |
| [`gobackup-archive-sftp.yaml`](gobackup-archive-sftp.yaml) | `gobackup` | SFTP | File archive (gobackup-only storage) |
| [`gobackup-enhanced-s3.yaml`](gobackup-enhanced-s3.yaml) | `gobackup` | S3 | MSSQL + daily/weekly/monthly schedules |
| [`resticprofile-sqlbak-s3.yaml`](resticprofile-sqlbak-s3.yaml) | `resticprofile` | S3 / MinIO | Native `.bak` path in restic snapshots |
| [`resticprofile-hooks-windows.yaml`](resticprofile-hooks-windows.yaml) | `resticprofile` | S3 / MinIO | Windows drive-letter path + operator `hooks` dump/cleanup |
| [`resticprofile-mssql-databases.yaml`](resticprofile-mssql-databases.yaml) | `resticprofile` | S3 / MinIO | MSSQL via `databases[]` (`bak`+compress and `bacpac`) |
| [`resticprofile-azure-sas.yaml`](resticprofile-azure-sas.yaml) | `resticprofile` | Azure | Archive + Azure **SAS** (or swap to `account_key_ref`) |

## Render

### Library (Go)

Import [`github.com/1k-off/reksicherung/configgen`](../../configgen/README.md)
for in-process generate (safe without OpenBao; unsafe only if you pass a
`Resolver`). `Generate` / `GenerateBytes` take only the YAML — `provider` and
`source_id` are inside the document. The package does not write files.

### CLI

From the repository root (after `go build` / installed `reksicherung` CLI):

```bash
# Needs OpenBao env for the unsafe file:
#   REKSICHERUNG_OPENBAO_ADDR + REKSICHERUNG_OPENBAO_TOKEN
# Writes /tmp/gobackup.safe.yml + /tmp/gobackup.unsafe.yml (+ bindings)
reksicherung configgen \
  -in examples/configgen/gobackup-mssql-s3.yaml \
  -out /tmp/gobackup.yml \
  -bindings /tmp/bindings.json

reksicherung configgen \
  -in examples/configgen/resticprofile-sqlbak-s3.yaml \
  -out /tmp/restic.yml \
  -bindings /tmp/bindings.json
```

- **`*.safe.yml`** — `$REKSICHERUNG_*` placeholders; deploy this and resolve at
  runtime (token or AppRole → `kv get`).
- **`*.unsafe.yml`** — secrets already substituted from OpenBao (`0600`);
  local/operator use only — never commit.

Optional `hooks.run_before` / `hooks.run_after` map to GoBackup
`before_script`/`after_script`. For resticprofile: Windows hooks become
pure PowerShell `<project>-backup.ps1` / `<project>-cleanup.ps1`
(+ `.unsafe.ps1`) referenced as `powershell -File C:\restic\config\…`.
Embed `openbao://…#key` in hook strings for secrets.

resticprofile accepts `databases[]` for `type: mssql` (`format: bacpac|bak`,
optional `compress` for bak, optional `dump_dir`). Auto dump/cleanup run
first, then operator hooks; artifacts are prepended to `archive.includes`.
postgres/mysql dump synthesis is not implemented. GoBackup accepts omitted
or `bacpac` only (rejects `bak` / `compress` / `dump_dir`). Operator-owned
dumps via hooks remain valid (`resticprofile-hooks-windows.yaml`).

## After render

1. Deploy **`*.safe.yml`** (not unsafe) to the backup host; wire bindings at runtime.
2. Ensure every `openbao://…#key` in the input exists in OpenBao.
3. Register the same storage for restore-check:
   [`reksicherung-add-source`](../../.agents/skills/reksicherung-add-source/SKILL.md)
   (catalog / OpenBao `source_id` must match I-CONFIGGEN `source_id`).

For restic catalog entries, set `backupPath` to the same absolute `.bak` path
used in `archive.includes` (see `resticprofile-sqlbak-s3.yaml`).

## Provider rules (short)

| | GoBackup | resticprofile |
| --- | --- | --- |
| Databases | `mssql`/`mysql`/`postgresql`; MSSQL bacpac only (reject bak/compress/dump_dir) | `mssql` (`format` bacpac or bak, optional `compress`/`dump_dir`); postgres/mysql dump not implemented |
| Hooks (`run_before` / `run_after`) | `before_script` / `after_script` | `backup.run-before` / `run-after` |
| Archive paths | POSIX or Windows drive-letter | POSIX or Windows drive-letter |
| SFTP | yes | no |
| Azure auth | exactly one of `account_sas_ref` / SP refs (no account key) | exactly one of `account_key_ref` / `account_sas_ref` |
| Encryption | optional openssl | **required** `encryption.password_ref` → `RESTIC_PASSWORD` |

## Schema fixtures

Machine-checkable copies also live under
`docs/schemas/fixtures/valid/configgen.*.yaml` (keep examples and fixtures in sync
when changing the contract).
