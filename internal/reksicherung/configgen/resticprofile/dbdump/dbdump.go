// Package dbdump synthesizes resticprofile dump and cleanup hook commands
// plus the archive artifact path for one I-CONFIGGEN database entry.
package dbdump

import (
	"fmt"
	"strings"

	"github.com/1k-off/reksicherung/internal/reksicherung/configgen/input"
)

// Plan is the dump/cleanup hook pair and the file path to include in the
// restic archive. Duplicate artifact safety is enforced by Generate, not here.
type Plan struct {
	Before   []string
	After    []string
	Artifact string
}

// StagingDir is the Windows dump directory for a project. dumpDirOverride,
// when set, wins after trimming trailing slashes; otherwise the v1 default
// is C:\restic\temp\<StableName(projectName)>.
func StagingDir(projectName, dumpDirOverride string) string {
	if strings.TrimSpace(dumpDirOverride) != "" {
		return strings.TrimRight(strings.TrimSpace(dumpDirOverride), `\ /`)
	}
	return `C:\restic\temp\` + input.StableName(projectName)
}

// Render returns dump (run-before) and cleanup (run-after) commands for db.
// postgresql and mysql are reserved: they fail closed with "not implemented".
func Render(db input.Database, stagingDir string) (Plan, error) {
	switch strings.ToLower(db.Type) {
	case "mssql":
		return renderMSSQL(db, stagingDir)
	case "postgresql", "mysql":
		return Plan{}, fmt.Errorf("resticprofile: database dump not implemented for type %q", db.Type)
	default:
		return Plan{}, fmt.Errorf("resticprofile: unsupported database type %q", db.Type)
	}
}

func winJoin(dir, name string) string {
	dir = strings.TrimRight(strings.TrimSpace(dir), `\ /`)
	return dir + `\` + name
}

func psQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}

func removeArtifact(path string) string {
	return "Remove-Item -LiteralPath " + psQuote(path) + " -Force -ErrorAction SilentlyContinue"
}
