package skills

import "embed"

//go:generate go run gen_content.go

// Content is the bundled Agent Skills tree copied from .agents/skills at
// generate/embed time. Top-level directories with SKILL.md are published skills.
//
//go:embed all:content
var Content embed.FS
