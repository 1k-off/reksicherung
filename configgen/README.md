# configgen (public library)

Render [I-CONFIGGEN](../docs/schemas/configgen-input.schema.json) YAML into
GoBackup or resticprofile configuration from Go — without shelling out to the
CLI and without importing `internal/`.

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
safe, err := configgen.GenerateBytes(configgen.ProviderGoBackup, data)
if err != nil {
    return err
}
// Write safe.SafeYAML yourself (e.g. 0644). Bindings are not secrets.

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

Operators can keep using:

```bash
reksicherung configgen -provider gobackup|resticprofile -in … -out … [-bindings …]
```

The CLI still **requires** OpenBao env for the unsafe file. Library callers may
generate safe-only without OpenBao.

See [`examples/configgen/`](../examples/configgen/) for sample inputs (fictional
refs only).
