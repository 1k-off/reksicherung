package skills

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestEmbedCoversAllSkillDirs(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	embedded, err := fs.ReadDir(Content, ".")
	if err != nil {
		t.Fatal(err)
	}
	embeddedSet := make(map[string]struct{}, len(embedded))
	for _, entry := range embedded {
		embeddedSet[entry.Name()] = struct{}{}
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		skillMD := filepath.Join(entry.Name(), "SKILL.md")
		if _, err := os.Stat(skillMD); err != nil {
			continue
		}
		if _, ok := embeddedSet[entry.Name()]; !ok {
			t.Fatalf("skill dir %q has SKILL.md but is missing from //go:embed in embed.go", entry.Name())
		}
	}
}
