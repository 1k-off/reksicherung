// Package skills holds the canonical Agent Skills tree for Reksicherung.
// Cursor/agents discover the same files via the .agents/skills junction/symlink.
package skills

import "embed"

// Content is the skill packages next to this file. Add a new //go:embed line
// when creating a top-level skill directory (see TestEmbedCoversAllSkillDirs).
//
//go:embed reksicherung-add-source
//go:embed reksicherung-airon-onboard
//go:embed reksicherung-bootstrap
//go:embed reksicherung-configgen
//go:embed reksicherung-index
//go:embed reksicherung-operate
//go:embed reksicherung-restore-check
//go:embed reksicherung-schedule-verify
var Content embed.FS
