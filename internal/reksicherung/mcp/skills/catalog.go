package skills

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	skillScheme       = "skill"
	skillIndexTTLMs   = int64(300000)
	skillCacheScope   = "public"
	maxSkillFiles     = 512
	maxSkillBytes     = 16 << 20
	skillMarkdownMIME = "text/markdown"
)

// Skill is one Agent Skills package rooted at a top-level directory that
// contains SKILL.md. Nested SKILL.md files under templates/ are supporting
// files of the parent package, not separate catalog entries.
type Skill struct {
	Name        string
	Description string
	Frontmatter map[string]any
	Files       []File
}

// File is one skill package member with integrity metadata for SEP-2640.
type File struct {
	RelPath string
	URI     string
	Size    int64
	Digest  string
	MIME    string
	Bytes   []byte
}

// Catalog indexes top-level skills from an fs.FS (typically the embedded tree).
type Catalog struct {
	skills []Skill
	byURI  map[string]*File
	byName map[string]*Skill
}

// LoadCatalog walks rootFS looking for immediate child directories that contain
// SKILL.md. The FS root should be the skills directory itself (content/).
func LoadCatalog(rootFS fs.FS) (*Catalog, error) {
	entries, err := fs.ReadDir(rootFS, ".")
	if err != nil {
		return nil, fmt.Errorf("read skills root: %w", err)
	}
	loaded := make([]Skill, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		skillMD := path.Join(name, "SKILL.md")
		if _, err := fs.Stat(rootFS, skillMD); err != nil {
			continue
		}
		skill, err := loadSkill(rootFS, name)
		if err != nil {
			return nil, err
		}
		loaded = append(loaded, *skill)
	}
	sort.Slice(loaded, func(i, j int) bool {
		return loaded[i].Name < loaded[j].Name
	})
	catalog := &Catalog{
		skills: loaded,
		byURI:  make(map[string]*File),
		byName: make(map[string]*Skill, len(loaded)),
	}
	for i := range catalog.skills {
		skill := &catalog.skills[i]
		if _, exists := catalog.byName[skill.Name]; exists {
			return nil, fmt.Errorf("duplicate skill name %q", skill.Name)
		}
		catalog.byName[skill.Name] = skill
		for j := range skill.Files {
			file := &skill.Files[j]
			catalog.byURI[file.URI] = file
		}
	}
	if len(catalog.skills) == 0 {
		return nil, fmt.Errorf("no skills found under skills root")
	}
	return catalog, nil
}

func loadSkill(rootFS fs.FS, dir string) (*Skill, error) {
	var files []File
	var totalBytes int64
	err := fs.WalkDir(rootFS, dir, func(filePath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		if !entry.Type().IsRegular() {
			return fmt.Errorf("skill %s: unsupported file type %s", dir, filePath)
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if info.Size() < 0 {
			return fmt.Errorf("skill %s: invalid size for %s", dir, filePath)
		}
		if len(files)+1 > maxSkillFiles {
			return fmt.Errorf("skill %s: exceeds %d file limit", dir, maxSkillFiles)
		}
		if totalBytes > maxSkillBytes-info.Size() {
			return fmt.Errorf("skill %s: exceeds %d byte limit", dir, maxSkillBytes)
		}
		data, err := fs.ReadFile(rootFS, filePath)
		if err != nil {
			return err
		}
		rel := strings.TrimPrefix(filePath, dir+"/")
		if rel == filePath || rel == "" {
			return fmt.Errorf("skill %s: invalid relative path for %s", dir, filePath)
		}
		sum := sha256.Sum256(data)
		files = append(files, File{
			RelPath: rel,
			URI:     skillURI(dir, rel),
			Size:    int64(len(data)),
			Digest:  "sha256:" + hex.EncodeToString(sum[:]),
			MIME:    mimeForPath(rel),
			Bytes:   data,
		})
		totalBytes += int64(len(data))
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(files, func(i, j int) bool { return files[i].RelPath < files[j].RelPath })

	var skillMD *File
	for i := range files {
		if files[i].RelPath == "SKILL.md" {
			skillMD = &files[i]
			break
		}
	}
	if skillMD == nil {
		return nil, fmt.Errorf("skill %s: missing SKILL.md", dir)
	}
	frontmatter, name, description, err := parseFrontmatter(skillMD.Bytes)
	if err != nil {
		return nil, fmt.Errorf("skill %s: %w", dir, err)
	}
	if name != dir {
		return nil, fmt.Errorf("skill %s: frontmatter name %q must match directory", dir, name)
	}
	return &Skill{
		Name:        name,
		Description: description,
		Frontmatter: frontmatter,
		Files:       files,
	}, nil
}

func parseFrontmatter(data []byte) (map[string]any, string, string, error) {
	text := string(data)
	if !strings.HasPrefix(text, "---\n") && !strings.HasPrefix(text, "---\r\n") {
		return nil, "", "", fmt.Errorf("SKILL.md missing YAML frontmatter")
	}
	rest := text[3:]
	rest = strings.TrimPrefix(rest, "\r\n")
	rest = strings.TrimPrefix(rest, "\n")
	end := strings.Index(rest, "\n---")
	if end < 0 {
		return nil, "", "", fmt.Errorf("SKILL.md frontmatter not terminated")
	}
	yamlBlock := rest[:end]
	var frontmatter map[string]any
	if err := yaml.Unmarshal([]byte(yamlBlock), &frontmatter); err != nil {
		return nil, "", "", fmt.Errorf("parse frontmatter: %w", err)
	}
	if frontmatter == nil {
		frontmatter = map[string]any{}
	}
	name, _ := frontmatter["name"].(string)
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, "", "", fmt.Errorf("frontmatter name is required")
	}
	description := frontmatterString(frontmatter["description"])
	if description == "" {
		return nil, "", "", fmt.Errorf("frontmatter description is required")
	}
	return frontmatter, name, description, nil
}

func frontmatterString(value any) string {
	switch typed := value.(type) {
	case string:
		return strings.TrimSpace(typed)
	case nil:
		return ""
	default:
		return strings.TrimSpace(fmt.Sprint(typed))
	}
}

func skillURI(skillName, relPath string) string {
	return skillScheme + "://" + skillName + "/" + path.Clean(relPath)
}

func mimeForPath(relPath string) string {
	lower := strings.ToLower(relPath)
	switch {
	case strings.HasSuffix(lower, ".md"):
		return skillMarkdownMIME
	case strings.HasSuffix(lower, ".yml"), strings.HasSuffix(lower, ".yaml"):
		return "application/yaml"
	case strings.HasSuffix(lower, ".json"):
		return "application/json"
	case strings.HasSuffix(lower, ".sh"):
		return "text/x-shellscript"
	case strings.HasSuffix(lower, ".ps1"):
		return "text/plain"
	case strings.HasSuffix(lower, ".example"):
		return "text/plain"
	default:
		return "application/octet-stream"
	}
}

func (c *Catalog) Skills() []Skill {
	out := make([]Skill, len(c.skills))
	copy(out, c.skills)
	return out
}

func (c *Catalog) Skill(name string) (*Skill, bool) {
	skill, ok := c.byName[name]
	return skill, ok
}

func (c *Catalog) File(uri string) (*File, bool) {
	file, ok := c.byURI[uri]
	return file, ok
}
