# configgen (public library)

Render [I-CONFIGGEN](../docs/schemas/configgen-input.schema.json) YAML into
GoBackup or resticprofile configuration from Go — without shelling out to the
CLI and without importing `internal/`.

Required YAML fields (source of truth — not comments, not CLI flags):

- `provider`: `gobackup` | `resticprofile`
- `source_id`: stable backup identity (`^[a-z0-9]+(-[a-z0-9]+)*$`, max 63)

## Usage

```go
import (
    "context"
    "os"

    "github.com/1k-off/reksicherung/configgen"
)

data, err := os.ReadFile("project.yml")
if err != nil {
    return err
}

// Safe path: validate + generate placeholders. No network.
// provider / source_id come from YAML; echoed on Result.
safe, err := configgen.GenerateBytes(data)
if err != nil {
    return err
}
// Write safe.SafeYAML yourself (e.g. 0644). Bindings are not secrets.
_ = safe.Provider
_ = safe.SourceID

// Opt-in unsafe resolve (network via your Resolver):
unsafe, err := configgen.ResolveUnsafe(ctx, safe, myOpenBaoResolver)
if err != nil {
    return err
}
// Write unsafe.UnsafeYAML with mode 0600. Never commit.
```

`Resolver` is a single method: resolve an `openbao://mount/path#key` string to
bytes. The library does not construct OpenBao clients or read tokens from the
environment — wire that in your process (CLI, Pulumi, tests with a fake map).

## `source_id`

Stable machine-readable backup identity used across:

- OpenBao KV `secret/reksicherung/sources/<source_id>`
- Catalog `backups[].id` / AppRole / restore-check / inventory
- Often the Azure container name (same naming rules)

Naming: lowercase letters, digits, hyphens between segments; max 63; no
`_`, `/`, `.`, spaces, or leading/trailing `-`.

Convention: `openbao://…/sources/<id>#…` refs must use the same `<id>` as
`source_id` (Validate fail-closes on mismatch). `storage.container` /
`path_prefix` often align but are not required to equal `source_id`.

Comments like `# source_id: aos` are human notes only — the YAML field is
authoritative.

## Security

- **Safe output** uses `$REKSICHERUNG_*` placeholders only.
- **Unsafe output contains secrets.** Write mode `0600`, keep off shared disks
  when possible, never commit, never log the bytes.
- `Generate` / `GenerateBytes` never contact the network.
- `ResolveUnsafe` is explicit opt-in; a nil resolver is an error (not a silent
  safe-only fallback on that call).
- Sidecar names: call `ValidSidecarName` before writing beside the config
  (rejects path separators and `..`).
- Do not put unsafe YAML/sidecar contents into error messages or logs.

## CLI

```bash
reksicherung configgen -in … -out … [-bindings …]
```

Provider and `source_id` come from the input YAML. The CLI still **requires**
OpenBao env for the unsafe file. Library callers may generate safe-only without
OpenBao.

See [`examples/configgen/`](../examples/configgen/) for sample inputs (fictional
refs only).
