package resticprofile

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/1k-off/reksicherung/internal/reksicherung/configgen/input"
)

func boolPtr(v bool) *bool { return &v }

func mssqlDB(name, database, format string, compress bool) input.Database {
	db := input.Database{
		Name: name, Type: "mssql", Host: "win-sql", Database: database,
		Format: format, Compress: compress,
	}
	if !strings.EqualFold(format, "bak") {
		db.UsernameRef = "openbao://secret/reksicherung/db/" + name + "#user"
		db.PasswordRef = "openbao://secret/reksicherung/db/" + name + "#pass"
	}
	return db
}

func sidecarContent(t *testing.T, r Result, name string) string {
	t.Helper()
	for _, sc := range r.Sidecars {
		if sc.Name == name {
			return string(sc.Content)
		}
	}
	t.Fatalf("missing sidecar %q in %#v", name, r.Sidecars)
	return ""
}

func TestValidateForProviderAcceptsWindowsDatabases(t *testing.T) {
	in := archiveInput()
	in.Archive = &input.Archive{Includes: []string{`C:\data`}}
	in.Databases = []input.Database{mssqlDB("app", "AppA", "", false)}
	if err := ValidateForProvider(in); err != nil {
		t.Fatalf("ValidateForProvider() = %v", err)
	}
	in.Archive = nil
	if err := ValidateForProvider(in); err != nil {
		t.Fatalf("databases-only ValidateForProvider() = %v", err)
	}
}

func TestGenerateSynthesizesMSSQLDatabases(t *testing.T) {
	in := archiveInput()
	in.Archive = &input.Archive{Includes: []string{`C:\inetpub\www\site`}}
	db := mssqlDB("app", "AppA", "bak", true)
	db.TrustServerCertificate = boolPtr(true)
	in.Databases = []input.Database{db}
	in.Hooks = input.Hooks{RunBefore: input.StringList{`Write-Host "operator"`}}
	result, err := Generate(in)
	if err != nil {
		t.Fatalf("Generate() = %v", err)
	}
	backup := mapAt(t, mapAt(t, decodeOutput(t, result.YAML), "service_name"), "backup")
	sources := backup["source"].([]any)
	if sources[0] != `C:\restic\temp\service_name\AppA.bak.zip` {
		t.Fatalf("source[0] = %#v", sources[0])
	}
	if sources[1] != `C:\inetpub\www\site` {
		t.Fatalf("source[1] = %#v", sources[1])
	}
	script := sidecarContent(t, result, "service_name-backup.ps1")
	if !strings.Contains(script, "Backup-SqlDatabase") || !strings.Contains(script, `Write-Host "operator"`) {
		t.Fatalf("script = %s", script)
	}
	if strings.Index(script, "Backup-SqlDatabase") > strings.Index(script, `Write-Host "operator"`) {
		t.Fatal("merge order wrong")
	}
	cleanup := sidecarContent(t, result, "service_name-cleanup.ps1")
	if !strings.Contains(cleanup, "Remove-Item") {
		t.Fatalf("cleanup = %s", cleanup)
	}
}

func TestGenerateCleanupOrderAutoThenOperator(t *testing.T) {
	in := archiveInput()
	in.Archive = nil
	in.Databases = []input.Database{mssqlDB("app", "AppA", "", false)}
	in.Hooks = input.Hooks{RunAfter: input.StringList{`Write-Host "operator-after"`}}
	result, err := Generate(in)
	if err != nil {
		t.Fatalf("Generate() = %v", err)
	}
	cleanup := sidecarContent(t, result, "service_name-cleanup.ps1")
	if strings.Index(cleanup, "Remove-Item") > strings.Index(cleanup, "operator-after") {
		t.Fatalf("cleanup order wrong: %s", cleanup)
	}
}

func TestGenerateDatabasesOnlyNilArchive(t *testing.T) {
	in := archiveInput()
	in.Archive = nil
	in.Databases = []input.Database{mssqlDB("app", "AppA", "", false)}
	result, err := Generate(in)
	if err != nil {
		t.Fatalf("Generate() = %v", err)
	}
	backup := mapAt(t, mapAt(t, decodeOutput(t, result.YAML), "service_name"), "backup")
	assertEqual(t, backup, "source", []any{`C:\restic\temp\service_name\AppA.bacpac`})
	assertEqual(t, backup, "run-before", []any{`powershell -File C:\restic\config\service_name-backup.ps1`})
	if in.Archive != nil {
		t.Fatal("input mutated")
	}
}

func TestGenerateDumpDirOverrideAndOrder(t *testing.T) {
	in := archiveInput()
	in.Archive = nil
	a := mssqlDB("a", "DbA", "bacpac", false)
	b := mssqlDB("b", "DbB", "bak", false)
	b.DumpDir = `D:\dumps\`
	in.Databases = []input.Database{a, b}
	result, err := Generate(in)
	if err != nil {
		t.Fatalf("Generate() = %v", err)
	}
	backup := mapAt(t, mapAt(t, decodeOutput(t, result.YAML), "service_name"), "backup")
	assertEqual(t, backup, "source", []any{`C:\restic\temp\service_name\DbA.bacpac`, `D:\dumps\DbB.bak`})
}

func TestGenerateRejectsDuplicateArtifacts(t *testing.T) {
	in := archiveInput()
	in.Archive = nil
	in.Databases = []input.Database{mssqlDB("a", "Same", "bacpac", false), mssqlDB("b", "Same", "bacpac", false)}
	if _, err := Generate(in); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("Generate() err = %v", err)
	}
}

func TestGenerateRejectsTooManyMergedHooks(t *testing.T) {
	in := archiveInput()
	in.Archive = nil
	in.Databases = []input.Database{mssqlDB("a", "DbA", "bacpac", false)}
	for i := 0; i < 128; i++ {
		in.Hooks.RunBefore = append(in.Hooks.RunBefore, "Write-Host x")
	}
	if _, err := Generate(in); err == nil || !strings.Contains(err.Error(), "128") {
		t.Fatalf("Generate() err = %v", err)
	}
}

func TestGenerateRejectsPostgresDatabase(t *testing.T) {
	in := archiveInput()
	in.Databases = []input.Database{{
		Name: "pg", Type: "postgresql", Host: "db", Database: "app",
		UsernameRef: "openbao://secret/reksicherung/db#u",
		PasswordRef: "openbao://secret/reksicherung/db#p",
	}}
	if _, err := Generate(in); err == nil {
		t.Fatal("Generate() accepted postgres")
	}
}

func TestGenerateMSSQLDatabasesExample(t *testing.T) {
	paths := []string{
		"../../../../examples/configgen/resticprofile-mssql-databases.yaml",
		"../../../../docs/schemas/fixtures/valid/configgen.resticprofile-mssql-databases.yaml",
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("ReadFile() error = %v", err)
			}
			in, err := input.Decode(bytes.NewReader(data))
			if err != nil {
				t.Fatalf("Decode() error = %v", err)
			}
			if err := in.Validate(); err != nil {
				t.Fatalf("Validate() error = %v", err)
			}
			result, err := Generate(in)
			if err != nil {
				t.Fatalf("Generate() error = %v", err)
			}
			backup := mapAt(t, mapAt(t, decodeOutput(t, result.YAML), "demo_win_sql"), "backup")
			assertEqual(t, backup, "source", []any{
				`C:\restic\temp\demo_win_sql\AppA.bak.zip`,
				`C:\restic\temp\demo_win_sql\OtherDb.bacpac`,
				`C:\inetpub\www\site`,
			})
			script := sidecarContent(t, result, "demo_win_sql-backup.ps1")
			if !strings.Contains(script, "Backup-SqlDatabase") ||
				!strings.Contains(script, "sqlpackage") ||
				!strings.Contains(script, `Write-Host "operator pre-step"`) {
				t.Fatalf("backup script = %s", script)
			}
			if strings.Index(script, "Backup-SqlDatabase") > strings.Index(script, `Write-Host "operator pre-step"`) {
				t.Fatal("operator hook must run after synthesized dumps")
			}
		})
	}
}

