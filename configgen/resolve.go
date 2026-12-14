package configgen

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/1k-off/reksicherung/internal/reksicherung/configgen/resolve"
	"github.com/1k-off/reksicherung/internal/reksicherung/secrets"
)

// UnsafeResult holds OpenBao-resolved documents. Contents are secrets —
// callers should write them with mode 0600 and must not commit them.
type UnsafeResult struct {
	UnsafeYAML []byte
	Sidecars   []Sidecar
}

// Resolver resolves openbao://mount/path#key references to secret bytes.
// Implementations must not log or otherwise expose resolved values.
type Resolver interface {
	Resolve(ctx context.Context, reference string) ([]byte, error)
}

// ResolverFunc adapts a function to the Resolver interface.
type ResolverFunc func(ctx context.Context, reference string) ([]byte, error)

// Resolve calls f.
func (f ResolverFunc) Resolve(ctx context.Context, reference string) ([]byte, error) {
	return f(ctx, reference)
}

// ResolveUnsafe substitutes $REKSICHERUNG_* placeholders in safe using bao.
// This is the only public path that performs network I/O (via bao).
//
// On failure, the returned UnsafeResult is empty and the error must not be
// assumed to contain secret material suitable for logging as-is.
func ResolveUnsafe(ctx context.Context, safe Result, bao Resolver) (UnsafeResult, error) {
	if bao == nil {
		return UnsafeResult{}, fmt.Errorf("configgen: resolver is required")
	}
	if len(safe.SafeYAML) == 0 {
		return UnsafeResult{}, fmt.Errorf("configgen: safe YAML is required")
	}
	for _, sc := range safe.Sidecars {
		if err := ValidSidecarName(sc.Name); err != nil {
			return UnsafeResult{}, err
		}
	}

	provider := resolverProvider{bao: bao}
	bindings := toInternalBindings(safe.Bindings)

	unsafeYAML, err := resolve.UnsafeYAML(ctx, safe.SafeYAML, bindings, provider)
	if err != nil {
		// resolve errors name env vars / refs, not secret values.
		return UnsafeResult{}, fmt.Errorf("configgen: unsafe render: %w", err)
	}

	sidecars := make([]Sidecar, 0, len(safe.Sidecars))
	for _, sc := range safe.Sidecars {
		unsafeContent, err := resolve.UnsafeText(ctx, sc.Content, bindings, provider)
		if err != nil {
			return UnsafeResult{}, fmt.Errorf("configgen: unsafe sidecar %s: %w", sc.Name, err)
		}
		sidecars = append(sidecars, Sidecar{
			Name:    sc.Name,
			Content: unsafeContent,
		})
	}
	return UnsafeResult{UnsafeYAML: unsafeYAML, Sidecars: sidecars}, nil
}

// resolverProvider adapts public Resolver to internal secrets.SecretProvider.
type resolverProvider struct {
	bao Resolver
}

func (p resolverProvider) Resolve(ctx context.Context, reference secrets.Reference) ([]byte, error) {
	raw, err := formatOpenBaoReference(reference)
	if err != nil {
		return nil, err
	}
	return p.bao.Resolve(ctx, raw)
}

func formatOpenBaoReference(ref secrets.Reference) (string, error) {
	if !ref.Valid() {
		return "", fmt.Errorf("configgen: invalid secret reference")
	}
	segments := strings.Split(ref.Path, "/")
	escaped := make([]string, len(segments))
	for i, segment := range segments {
		escaped[i] = url.PathEscape(segment)
	}
	return "openbao://" + url.PathEscape(ref.Mount) + "/" + strings.Join(escaped, "/") + "#" + url.PathEscape(ref.Key), nil
}
