package configgen_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/1k-off/reksicherung/configgen"
)

type fakeResolver map[string]string

func (f fakeResolver) Resolve(_ context.Context, reference string) ([]byte, error) {
	value, ok := f[reference]
	if !ok {
		return nil, errors.New("not found")
	}
	return []byte(value), nil
}

func TestResolveUnsafeSubstitutesWithFakeBao(t *testing.T) {
	safe := configgen.Result{
		SafeYAML: []byte("password: $REKSICHERUNG_ENCRYPTION_PASSWORD\n"),
		Bindings: []configgen.Binding{{
			EnvironmentVariable: "REKSICHERUNG_ENCRYPTION_PASSWORD",
			SecretReference:     "openbao://secret/enc#password",
		}},
	}
	bao := fakeResolver{"openbao://secret/enc#password": "s3cret-value"}

	got, err := configgen.ResolveUnsafe(context.Background(), safe, bao)
	if err != nil {
		t.Fatalf("ResolveUnsafe() error = %v", err)
	}
	if !strings.Contains(string(got.UnsafeYAML), "s3cret-value") {
		t.Fatalf("missing secret in unsafe YAML: %s", got.UnsafeYAML)
	}
	if strings.Contains(string(got.UnsafeYAML), "$REKSICHERUNG_") {
		t.Fatalf("placeholders remain: %s", got.UnsafeYAML)
	}
}

func TestResolveUnsafeSidecars(t *testing.T) {
	safe := configgen.Result{
		SafeYAML: []byte("version: \"1\"\n"),
		Bindings: []configgen.Binding{{
			EnvironmentVariable: "REKSICHERUNG_HOOKS_PATH",
			SecretReference:     "openbao://secret/paths#tmp",
		}},
		Sidecars: []configgen.Sidecar{{
			Name:    "demo-cleanup.ps1",
			Content: []byte("Remove-Item '$REKSICHERUNG_HOOKS_PATH'\n"),
		}},
	}
	bao := fakeResolver{"openbao://secret/paths#tmp": `C:\temp\x.bak`}

	got, err := configgen.ResolveUnsafe(context.Background(), safe, bao)
	if err != nil {
		t.Fatalf("ResolveUnsafe() error = %v", err)
	}
	if len(got.Sidecars) != 1 || !strings.Contains(string(got.Sidecars[0].Content), `C:\temp\x.bak`) {
		t.Fatalf("sidecars = %#v", got.Sidecars)
	}
}

func TestResolveUnsafeRequiresResolver(t *testing.T) {
	_, err := configgen.ResolveUnsafe(context.Background(), configgen.Result{SafeYAML: []byte("a: 1\n")}, nil)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestResolveUnsafeFailsClosedNoPartial(t *testing.T) {
	safe := configgen.Result{
		SafeYAML: []byte("password: $REKSICHERUNG_ENCRYPTION_PASSWORD\n"),
		Bindings: []configgen.Binding{{
			EnvironmentVariable: "REKSICHERUNG_ENCRYPTION_PASSWORD",
			SecretReference:     "openbao://secret/enc#password",
		}},
		Sidecars: []configgen.Sidecar{{
			Name:    "demo-backup.ps1",
			Content: []byte("$REKSICHERUNG_ENCRYPTION_PASSWORD\n"),
		}},
	}
	got, err := configgen.ResolveUnsafe(context.Background(), safe, fakeResolver{})
	if err == nil {
		t.Fatal("expected error")
	}
	if len(got.UnsafeYAML) != 0 || len(got.Sidecars) != 0 {
		t.Fatalf("partial unsafe returned: %#v", got)
	}
	if strings.Contains(err.Error(), "s3cret") || strings.Contains(err.Error(), "password:") {
		t.Fatalf("error appears to include secret material: %v", err)
	}
}

func TestResolveUnsafeRejectsBadSidecarName(t *testing.T) {
	safe := configgen.Result{
		SafeYAML: []byte("a: 1\n"),
		Sidecars: []configgen.Sidecar{{Name: "../evil.ps1", Content: []byte("x")}},
	}
	_, err := configgen.ResolveUnsafe(context.Background(), safe, fakeResolver{})
	if err == nil {
		t.Fatal("expected error")
	}
}
