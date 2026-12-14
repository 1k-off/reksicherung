package dbdump

import (
	"strings"
	"testing"

	"github.com/1k-off/reksicherung/internal/reksicherung/configgen/input"
)

func TestRenderMSSQLBacpac(t *testing.T) {
	db := input.Database{
		Name: "main", Type: "mssql", Host: `.\SQLEXPRESS`, Database: "AppA",
		UsernameRef:            "openbao://secret/reksicherung/db#user",
		PasswordRef:            "openbao://secret/reksicherung/db#pass",
		TrustServerCertificate: boolPtr(true),
		IgnoreSchemaCheck:      true,
		Format:                 "bacpac",
	}
	plan, err := Render(db, `C:\restic\temp\demo`)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Artifact != `C:\restic\temp\demo\AppA.bacpac` {
		t.Fatalf("artifact = %q", plan.Artifact)
	}
	if len(plan.Before) != 4 {
		t.Fatalf("before = %#v", plan.Before)
	}
	if !strings.Contains(plan.Before[0], `New-Item -ItemType Directory -Force -Path 'C:\restic\temp\demo'`) {
		t.Fatalf("missing staging mkdir: %#v", plan.Before[0])
	}
	if !strings.Contains(plan.Before[1], "sqlpackage.exe") {
		t.Fatalf("before sqlpackage = %#v", plan.Before[1])
	}
	if !strings.Contains(plan.Before[1], "/p:VerifyExtraction=false") {
		t.Fatalf("missing VerifyExtraction=false: %s", plan.Before[1])
	}
	if !strings.Contains(plan.Before[1], db.PasswordRef) {
		t.Fatal("password ref not embedded")
	}
	if !strings.Contains(plan.Before[2], "$LASTEXITCODE") {
		t.Fatalf("missing sqlpackage exit check: %#v", plan.Before[2])
	}
	if !strings.Contains(plan.Before[3], "bacpac missing after export") {
		t.Fatalf("missing artifact check: %#v", plan.Before[3])
	}
	if len(plan.After) != 1 || !strings.Contains(plan.After[0], plan.Artifact) {
		t.Fatalf("after = %#v", plan.After)
	}
}

func TestRenderMSSQLBakCompress(t *testing.T) {
	db := input.Database{
		Name: "main", Type: "mssql", Host: `WIN\SQL2022`, Database: "AppA",
		UsernameRef: "openbao://secret/reksicherung/db#user",
		PasswordRef: "openbao://secret/reksicherung/db#pass",
		Format:      "bak", Compress: true,
	}
	plan, err := Render(db, `C:\restic\temp\demo`)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Artifact != `C:\restic\temp\demo\AppA.bak.zip` {
		t.Fatalf("artifact = %q", plan.Artifact)
	}
	joined := strings.Join(plan.Before, "\n")
	for _, needle := range []string{"Backup-SqlDatabase", "7z.exe", "Remove-Item"} {
		if !strings.Contains(joined, needle) {
			t.Fatalf("missing %q in %s", needle, joined)
		}
	}
}

func TestRenderPostgresNotImplemented(t *testing.T) {
	_, err := Render(input.Database{Type: "postgresql", Database: "x", Host: "h", Name: "n",
		UsernameRef: "openbao://secret/reksicherung/db#u",
		PasswordRef: "openbao://secret/reksicherung/db#p"}, `C:\restic\temp\demo`)
	if err == nil || !strings.Contains(err.Error(), "not implemented") {
		t.Fatalf("err = %v", err)
	}
}

func TestStagingDirDefault(t *testing.T) {
	got := StagingDir("My Project", "")
	if got != `C:\restic\temp\my_project` {
		t.Fatalf("got %q", got)
	}
}

func TestRenderMSSQLBak(t *testing.T) {
	db := input.Database{
		Name: "main", Type: "mssql", Host: `WIN\SQL2022`, Database: "AppA",
		// Optional for bak (Windows auth); if set they must not appear in commands.
		UsernameRef: "openbao://secret/reksicherung/db#user",
		PasswordRef: "openbao://secret/reksicherung/db#pass",
		Format:      "bak",
	}
	plan, err := Render(db, `C:\restic\temp\demo`)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Artifact != `C:\restic\temp\demo\AppA.bak` {
		t.Fatalf("artifact = %q", plan.Artifact)
	}
	if len(plan.Before) != 3 {
		t.Fatalf("before = %#v", plan.Before)
	}
	if !strings.Contains(plan.Before[0], `New-Item -ItemType Directory -Force -Path 'C:\restic\temp\demo'`) {
		t.Fatalf("missing staging mkdir: %#v", plan.Before[0])
	}
	if !strings.Contains(plan.Before[1], "Backup-SqlDatabase") {
		t.Fatalf("before[1] = %q", plan.Before[1])
	}
	if strings.Contains(plan.Before[1], db.PasswordRef) || strings.Contains(plan.Before[1], db.UsernameRef) {
		t.Fatal("bak commands must not interpolate SQL auth refs")
	}
	if !strings.Contains(plan.Before[2], "Length -eq 0") {
		t.Fatalf("missing empty-file check: %q", plan.Before[2])
	}
	joined := strings.Join(plan.Before, "\n")
	if strings.Contains(joined, "7z.exe") {
		t.Fatalf("uncompressed bak must not zip: %s", joined)
	}
	if len(plan.After) != 1 || !strings.Contains(plan.After[0], plan.Artifact) {
		t.Fatalf("after = %#v", plan.After)
	}
}

func TestRenderMSSQLBakCompressCommandShape(t *testing.T) {
	db := input.Database{
		Name: "main", Type: "mssql", Host: `WIN\SQL2022`, Database: "AppA",
		UsernameRef: "openbao://secret/reksicherung/db#user",
		PasswordRef: "openbao://secret/reksicherung/db#pass",
		Format:      "bak", Compress: true,
	}
	plan, err := Render(db, `C:\restic\temp\demo`)
	if err != nil {
		t.Fatal(err)
	}
	bak := `C:\restic\temp\demo\AppA.bak`
	zip := `C:\restic\temp\demo\AppA.bak.zip`
	if len(plan.Before) != 8 {
		t.Fatalf("before len = %d: %#v", len(plan.Before), plan.Before)
	}
	needles := []string{
		`New-Item -ItemType Directory -Force -Path 'C:\restic\temp\demo'`,
		"Backup-SqlDatabase -ServerInstance 'WIN\\SQL2022' -Database 'AppA' -BackupFile '" + bak + "' -Initialize -ErrorAction Stop",
		"Length -eq 0",
		"Test-Path -LiteralPath '" + zip + "'",
		`& 'C:\Program Files\7-Zip\7z.exe' a -tzip '` + zip + `' '` + bak + `'`,
		"$LASTEXITCODE",
		"Length -le 22",
		"Remove-Item -LiteralPath '" + bak + "'",
	}
	for i, needle := range needles {
		if !strings.Contains(plan.Before[i], needle) {
			t.Fatalf("before[%d] missing %q: %s", i, needle, plan.Before[i])
		}
	}
}

func TestRenderMSSQLBacpacCommandShape(t *testing.T) {
	db := input.Database{
		Name: "main", Type: "mssql", Host: `.\SQLEXPRESS`, Database: "AppA",
		UsernameRef:            "openbao://secret/reksicherung/db#user",
		PasswordRef:            "openbao://secret/reksicherung/db#pass",
		TrustServerCertificate: boolPtr(true),
		IgnoreSchemaCheck:      true,
		Format:                 "bacpac",
	}
	plan, err := Render(db, `C:\restic\temp\demo`)
	if err != nil {
		t.Fatal(err)
	}
	want := `C:\bin\sqlpackage\sqlpackage.exe /Action:Export /SourceDatabaseName:AppA /SourceUser:openbao://secret/reksicherung/db#user /SourcePassword:openbao://secret/reksicherung/db#pass /SourceServerName:.\SQLEXPRESS /SourceTrustServerCertificate:True /OverwriteFiles:True /p:VerifyExtraction=false /TargetFile:C:\restic\temp\demo\AppA.bacpac`
	if plan.Before[1] != want {
		t.Fatalf("before = %q\nwant   = %q", plan.Before[1], want)
	}
	if plan.After[0] != `Remove-Item -LiteralPath 'C:\restic\temp\demo\AppA.bacpac' -Force -ErrorAction SilentlyContinue` {
		t.Fatalf("after = %q", plan.After[0])
	}
}

func TestRenderMSSQLBacpacDefaults(t *testing.T) {
	db := input.Database{
		Name: "main", Type: "mssql", Host: `.\SQLEXPRESS`, Database: "AppA",
		UsernameRef: "openbao://secret/reksicherung/db#user",
		PasswordRef: "openbao://secret/reksicherung/db#pass",
	}
	plan, err := Render(db, `C:\restic\temp\demo`)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Artifact != `C:\restic\temp\demo\AppA.bacpac` {
		t.Fatalf("artifact = %q", plan.Artifact)
	}
	cmd := plan.Before[1]
	if !strings.Contains(cmd, "/p:VerifyExtraction=true") {
		t.Fatalf("default VerifyExtraction missing: %s", cmd)
	}
	if strings.Contains(cmd, "/SourceTrustServerCertificate") {
		t.Fatalf("trust cert flag without true: %s", cmd)
	}
}

func TestRenderMySQLNotImplemented(t *testing.T) {
	_, err := Render(input.Database{Type: "mysql", Database: "x", Host: "h", Name: "n",
		UsernameRef: "openbao://secret/reksicherung/db#u",
		PasswordRef: "openbao://secret/reksicherung/db#p"}, `C:\restic\temp\demo`)
	if err == nil || !strings.Contains(err.Error(), "not implemented") {
		t.Fatalf("err = %v", err)
	}
}

func TestRenderUnsupportedType(t *testing.T) {
	_, err := Render(input.Database{Type: "oracle", Database: "x", Host: "h", Name: "n"}, `C:\restic\temp\demo`)
	if err == nil || !strings.Contains(err.Error(), "unsupported") {
		t.Fatalf("err = %v", err)
	}
}

func TestStagingDirOverride(t *testing.T) {
	got := StagingDir("My Project", `C:\custom\temp\ `)
	if got != `C:\custom\temp` {
		t.Fatalf("got %q", got)
	}
}

func TestRenderMSSQLBakCompressThrowQuotesDatabaseName(t *testing.T) {
	db := input.Database{
		Name: "main", Type: "mssql", Host: `WIN\SQL2022`, Database: `App"A$x`,
		UsernameRef: "openbao://secret/reksicherung/db#user",
		PasswordRef: "openbao://secret/reksicherung/db#pass",
		Format:      "bak", Compress: true,
	}
	plan, err := Render(db, `C:\restic\temp\demo`)
	if err != nil {
		t.Fatal(err)
	}
	var throwLine string
	for _, cmd := range plan.Before {
		if strings.Contains(cmd, "throw") && strings.Contains(cmd, "7-Zip failed") {
			throwLine = cmd
			break
		}
	}
	if throwLine == "" {
		t.Fatalf("missing 7-Zip throw line in %#v", plan.Before)
	}
	if strings.Contains(throwLine, `"7-Zip failed`) {
		t.Fatalf("throw embeds database name in a double-quoted string: %s", throwLine)
	}
	want := "throw " + psQuote("7-Zip failed for "+db.Database+" with exit code ") + "+$LASTEXITCODE"
	if !strings.Contains(throwLine, want) {
		t.Fatalf("throw not safely quoted:\ngot  %s\nwant substring %s", throwLine, want)
	}
}

func TestRenderMSSQLEscapesPowerShellQuotes(t *testing.T) {
	db := input.Database{
		Name: "main", Type: "mssql", Host: `WIN'SQL`, Database: "App'A",
		UsernameRef: "openbao://secret/reksicherung/db#user",
		PasswordRef: "openbao://secret/reksicherung/db#pass",
		Format:      "bak",
	}
	plan, err := Render(db, `C:\restic\temp\demo`)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(plan.Before[1], `'WIN''SQL'`) {
		t.Fatalf("host not escaped: %s", plan.Before[1])
	}
	if !strings.Contains(plan.Before[1], `'App''A'`) {
		t.Fatalf("database not escaped: %s", plan.Before[1])
	}
}

func boolPtr(v bool) *bool { return &v }
