package skills

import (
	"io/fs"
	"testing"
	"testing/fstest"
)

func TestLoadCatalogTopLevelOnly(t *testing.T) {
	fsys := fstest.MapFS{
		"reksicherung-index/SKILL.md": &fstest.MapFile{Data: []byte("---\nname: reksicherung-index\ndescription: Index skill\n---\n\n# Index\n")},
		"reksicherung-index/notes.md": &fstest.MapFile{Data: []byte("# notes\n")},
		"reksicherung-index/templates/skills/nested/SKILL.md": &fstest.MapFile{
			Data: []byte("---\nname: nested\ndescription: Nested template skill\n---\n\n# Nested\n"),
		},
		"README.md": &fstest.MapFile{Data: []byte("ignore\n")},
	}
	catalog, err := LoadCatalog(fsys)
	if err != nil {
		t.Fatal(err)
	}
	if len(catalog.Skills()) != 1 {
		t.Fatalf("skills = %d, want 1 top-level", len(catalog.Skills()))
	}
	skill := catalog.Skills()[0]
	if skill.Name != "reksicherung-index" {
		t.Fatalf("name = %q", skill.Name)
	}
	if _, ok := catalog.File("skill://reksicherung-index/templates/skills/nested/SKILL.md"); !ok {
		t.Fatal("nested SKILL.md should be a supporting file of the parent skill")
	}
	if _, ok := catalog.Skill("nested"); ok {
		t.Fatal("nested SKILL.md must not be a separate catalog skill")
	}
}

func TestLoadCatalogRejectsNameMismatch(t *testing.T) {
	fsys := fstest.MapFS{
		"wrong-dir/SKILL.md": &fstest.MapFile{Data: []byte("---\nname: other-name\ndescription: x\n---\n\n# X\n")},
	}
	if _, err := LoadCatalog(fsys); err == nil {
		t.Fatal("expected name mismatch error")
	}
}

func TestEmbeddedContentCatalog(t *testing.T) {
	root, err := SubContent(Content)
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := LoadCatalog(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(catalog.Skills()) < 7 {
		t.Fatalf("embedded skills = %d, want at least the top-level internal/skills packages", len(catalog.Skills()))
	}
	var names []string
	for _, skill := range catalog.Skills() {
		names = append(names, skill.Name)
		if _, err := fs.Stat(root, skill.Name+"/SKILL.md"); err != nil {
			t.Fatalf("missing SKILL.md for %s: %v", skill.Name, err)
		}
	}
	t.Logf("embedded skills: %v", names)
}
