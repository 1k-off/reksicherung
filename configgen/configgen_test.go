package configgen_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/1k-off/reksicherung/configgen"
)

func TestGenerateGoBackupSafeNoNetwork(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "examples", "configgen", "gobackup-mysql-s3.yaml"))
	if err != nil {
		t.Fatalf("read example: %v", err)
	}
	result, err := configgen.GenerateBytes(data)
	if err != nil {
		t.Fatalf("GenerateBytes() error = %v", err)
	}
	if result.Provider != configgen.ProviderGoBackup {
		t.Fatalf("Provider = %q", result.Provider)
	}
	if result.SourceID != "demo-mysql" {
		t.Fatalf("SourceID = %q", result.SourceID)
	}
	if len(result.SafeYAML) == 0 {
		t.Fatal("SafeYAML empty")
	}
	if !strings.Contains(string(result.SafeYAML), "$REKSICHERUNG_") {
		t.Fatalf("expected placeholders in safe YAML:\n%s", result.SafeYAML)
	}
	if len(result.Bindings) == 0 {
		t.Fatal("expected bindings")
	}
	for _, b := range result.Bindings {
		if b.EnvironmentVariable == "" || b.SecretReference == "" {
			t.Fatalf("incomplete binding: %#v", b)
		}
		if !strings.HasPrefix(b.SecretReference, "openbao://") {
			t.Fatalf("binding ref = %q", b.SecretReference)
		}
	}
}

func TestGenerateResticprofileSafeNoNetwork(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "examples", "configgen", "resticprofile-sqlbak-s3.yaml"))
	if err != nil {
		t.Fatalf("read example: %v", err)
	}
	result, err := configgen.GenerateBytes(data)
	if err != nil {
		t.Fatalf("GenerateBytes() error = %v", err)
	}
	if result.Provider != configgen.ProviderResticprofile {
		t.Fatalf("Provider = %q", result.Provider)
	}
	if result.SourceID == "" {
		t.Fatal("SourceID empty")
	}
	if !strings.Contains(string(result.SafeYAML), "version:") {
		t.Fatalf("unexpected safe YAML:\n%s", result.SafeYAML)
	}
	if len(result.Bindings) == 0 {
		t.Fatal("expected bindings")
	}
}

func TestGenerateRejectsMissingProvider(t *testing.T) {
	yaml := []byte(`source_id: demo-app
project: {name: demo-app}
storage: {type: s3, bucket: backups}
schedules: {cron: "0 5 * * *", healthcheck_url_ref: openbao://secret/reksicherung/healthchecks#url}
archive: {includes: [/var/lib/app]}
`)
	_, err := configgen.GenerateBytes(yaml)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestValidSidecarName(t *testing.T) {
	if err := configgen.ValidSidecarName("demo-backup.ps1"); err != nil {
		t.Fatalf("ValidSidecarName(ok) = %v", err)
	}
	for _, bad := range []string{"", "../x.ps1", `dir\x.ps1`, "a/b.ps1", "weird name.ps1"} {
		if err := configgen.ValidSidecarName(bad); err == nil {
			t.Fatalf("ValidSidecarName(%q) unexpectedly ok", bad)
		}
	}
}
