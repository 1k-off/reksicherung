// Package configgen is the public library API for rendering I-CONFIGGEN YAML
// into GoBackup or resticprofile configuration.
//
// Generate paths are secret-safe (placeholders only) and never contact the
// network. ResolveUnsafe is an explicit opt-in that substitutes OpenBao-backed
// bindings via a caller-supplied Resolver; the returned documents contain
// secrets and must be handled carefully (write mode 0600, never commit).
//
// This package does not perform file I/O. Callers own reading inputs and
// writing outputs. It is a thin facade over internal generate/validate — it
// does not reimplement those pipelines.
package configgen

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"github.com/1k-off/reksicherung/internal/reksicherung/configgen/gobackup"
	"github.com/1k-off/reksicherung/internal/reksicherung/configgen/input"
	"github.com/1k-off/reksicherung/internal/reksicherung/configgen/resticprofile"
)

// Provider selects the target configuration format.
type Provider string

const (
	// ProviderGoBackup renders GoBackup docker-oriented YAML.
	ProviderGoBackup Provider = "gobackup"
	// ProviderResticprofile renders resticprofile v1 YAML (+ optional sidecars).
	ProviderResticprofile Provider = "resticprofile"
)

// Binding maps a runtime environment variable to an OpenBao secret reference.
// It never carries a resolved secret value.
type Binding struct {
	EnvironmentVariable string `json:"environment_variable"`
	SecretReference     string `json:"secret_reference"`
}

// Sidecar is a companion file (e.g. Windows hook script) emitted next to the
// main YAML. Name must be a basename; use ValidSidecarName before writing.
type Sidecar struct {
	Name    string
	Content []byte
}

// Result is the secret-safe generate output. SafeYAML and Sidecars may contain
// $REKSICHERUNG_* placeholders; Bindings describe how to resolve them.
type Result struct {
	SafeYAML []byte
	Bindings []Binding
	Sidecars []Sidecar
}

// GenerateBytes validates I-CONFIGGEN YAML and renders safe provider output.
// It does not contact the network and does not write files.
func GenerateBytes(provider Provider, in []byte) (Result, error) {
	return Generate(provider, bytes.NewReader(in))
}

// Generate validates I-CONFIGGEN YAML from r and renders safe provider output.
// It does not contact the network and does not write files.
func Generate(provider Provider, r io.Reader) (Result, error) {
	if r == nil {
		return Result{}, fmt.Errorf("configgen: input reader is required")
	}
	decoded, err := input.Decode(r)
	if err != nil {
		return Result{}, err
	}
	if err := decoded.Validate(); err != nil {
		return Result{}, err
	}

	switch Provider(strings.ToLower(strings.TrimSpace(string(provider)))) {
	case ProviderGoBackup:
		out, err := gobackup.Generate(decoded)
		if err != nil {
			return Result{}, err
		}
		return Result{
			SafeYAML: append([]byte(nil), out.YAML...),
			Bindings: mapBindings(out.Bindings),
		}, nil
	case ProviderResticprofile:
		out, err := resticprofile.Generate(decoded)
		if err != nil {
			return Result{}, err
		}
		sidecars := make([]Sidecar, len(out.Sidecars))
		for i, sc := range out.Sidecars {
			if err := ValidSidecarName(sc.Name); err != nil {
				return Result{}, err
			}
			sidecars[i] = Sidecar{
				Name:    sc.Name,
				Content: append([]byte(nil), sc.Content...),
			}
		}
		return Result{
			SafeYAML: append([]byte(nil), out.YAML...),
			Bindings: mapBindings(out.Bindings),
			Sidecars: sidecars,
		}, nil
	default:
		return Result{}, fmt.Errorf("configgen: unsupported provider %q (want gobackup or resticprofile)", provider)
	}
}

// ValidSidecarName reports whether name is safe to write beside the config
// (basename only; rejects path separators and "..").
func ValidSidecarName(name string) error {
	return resticprofile.ValidSidecarName(name)
}

func mapBindings(in []input.Binding) []Binding {
	if len(in) == 0 {
		return nil
	}
	out := make([]Binding, len(in))
	for i, b := range in {
		out[i] = Binding{
			EnvironmentVariable: b.EnvironmentVariable,
			SecretReference:     b.SecretReference,
		}
	}
	return out
}

func toInternalBindings(in []Binding) []input.Binding {
	if len(in) == 0 {
		return nil
	}
	out := make([]input.Binding, len(in))
	for i, b := range in {
		out[i] = input.Binding{
			EnvironmentVariable: b.EnvironmentVariable,
			SecretReference:     b.SecretReference,
		}
	}
	return out
}
