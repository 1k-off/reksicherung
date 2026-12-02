package skills

import (
	"io/fs"

	agentskills "github.com/1k-off/reksicherung/internal/skills"
)

// Content is the canonical Agent Skills FS (internal/skills).
var Content = agentskills.Content

// SubContent returns Content as-is (skills live at the FS root).
func SubContent(embedded fs.FS) (fs.FS, error) {
	return embedded, nil
}
