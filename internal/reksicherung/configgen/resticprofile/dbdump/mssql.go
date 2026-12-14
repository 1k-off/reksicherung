package dbdump

import (
	"fmt"
	"strings"

	"github.com/1k-off/reksicherung/internal/reksicherung/configgen/input"
)

const (
	sqlpackagePath = `C:\bin\sqlpackage\sqlpackage.exe`
	sevenZipPath   = `C:\Program Files\7-Zip\7z.exe`
)

func renderMSSQL(db input.Database, stagingDir string) (Plan, error) {
	format := strings.ToLower(strings.TrimSpace(db.Format))
	if format == "" {
		format = "bacpac"
	}
	switch format {
	case "bacpac":
		return renderBacpac(db, stagingDir)
	case "bak":
		return renderBak(db, stagingDir), nil
	default:
		return Plan{}, fmt.Errorf("resticprofile: unsupported mssql format %q", db.Format)
	}
}

func ensureStagingDir(stagingDir string) string {
	return fmt.Sprintf("New-Item -ItemType Directory -Force -Path %s | Out-Null", psQuote(stagingDir))
}

func renderBacpac(db input.Database, stagingDir string) (Plan, error) {
	if strings.TrimSpace(db.UsernameRef) == "" || strings.TrimSpace(db.PasswordRef) == "" {
		return Plan{}, fmt.Errorf("resticprofile: mssql bacpac requires username_ref and password_ref")
	}
	artifact := winJoin(stagingDir, db.Database+".bacpac")
	verify := "true"
	if db.IgnoreSchemaCheck {
		verify = "false"
	}
	var b strings.Builder
	b.WriteString(sqlpackagePath)
	b.WriteString(" /Action:Export")
	b.WriteString(" /SourceDatabaseName:")
	b.WriteString(db.Database)
	b.WriteString(" /SourceUser:")
	b.WriteString(db.UsernameRef)
	b.WriteString(" /SourcePassword:")
	b.WriteString(db.PasswordRef)
	b.WriteString(" /SourceServerName:")
	b.WriteString(db.Host)
	if db.TrustServerCertificate != nil && *db.TrustServerCertificate {
		b.WriteString(" /SourceTrustServerCertificate:True")
	}
	b.WriteString(" /OverwriteFiles:True")
	b.WriteString(" /p:VerifyExtraction=")
	b.WriteString(verify)
	b.WriteString(" /TargetFile:")
	b.WriteString(artifact)
	exitCheck := fmt.Sprintf("if ($LASTEXITCODE -ne 0) { throw %s+$LASTEXITCODE }",
		psQuote("sqlpackage failed for "+db.Database+" with exit code "))
	missing := fmt.Sprintf("if (-not (Test-Path -LiteralPath %s)) { throw %s }",
		psQuote(artifact), psQuote("bacpac missing after export: "+artifact))
	return Plan{
		Before:   []string{ensureStagingDir(stagingDir), b.String(), exitCheck, missing},
		After:    []string{removeArtifact(artifact)},
		Artifact: artifact,
	}, nil
}

func renderBak(db input.Database, stagingDir string) Plan {
	bak := winJoin(stagingDir, db.Database+".bak")
	mkdir := ensureStagingDir(stagingDir)
	backup := fmt.Sprintf("Backup-SqlDatabase -ServerInstance %s -Database %s -BackupFile %s -Initialize -ErrorAction Stop",
		psQuote(db.Host), psQuote(db.Database), psQuote(bak))
	emptyBak := fmt.Sprintf("if ((Get-Item -LiteralPath %s -ErrorAction Stop).Length -eq 0) { throw %s }",
		psQuote(bak), psQuote("SQL backup file is empty: "+bak))
	if !db.Compress {
		return Plan{
			Before:   []string{mkdir, backup, emptyBak},
			After:    []string{removeArtifact(bak)},
			Artifact: bak,
		}
	}

	zip := bak + ".zip"
	removeExisting := fmt.Sprintf("if (Test-Path -LiteralPath %s) { Remove-Item -LiteralPath %s }", psQuote(zip), psQuote(zip))
	zipCmd := fmt.Sprintf("& %s a -tzip %s %s", psQuote(sevenZipPath), psQuote(zip), psQuote(bak))
	exitCheck := fmt.Sprintf("if ($LASTEXITCODE -ne 0) { throw %s+$LASTEXITCODE }",
		psQuote("7-Zip failed for "+db.Database+" with exit code "))
	emptyZip := fmt.Sprintf("if ((Get-Item -LiteralPath %s -ErrorAction Stop).Length -le 22) { throw %s }",
		psQuote(zip), psQuote("ZIP archive is empty: "+zip))
	removeBak := "Remove-Item -LiteralPath " + psQuote(bak)
	return Plan{
		Before:   []string{mkdir, backup, emptyBak, removeExisting, zipCmd, exitCheck, emptyZip, removeBak},
		After:    []string{removeArtifact(zip)},
		Artifact: zip,
	}
}
