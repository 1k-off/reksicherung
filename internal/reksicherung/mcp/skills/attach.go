package skills

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const skillsExtensionID = "io.modelcontextprotocol/skills"

// ExtensionID is the SEP-2640 Skills extension capability key.
func ExtensionID() string { return skillsExtensionID }

// ExtensionSettings is the io.modelcontextprotocol/skills capability object.
// directoryRead is false until resources/directory/read is implemented.
func ExtensionSettings() map[string]any {
	return map[string]any{"directoryRead": false}
}

type listSkillsParams struct {
	mcp.ParamsBase
	Cursor string `json:"cursor,omitempty"`
}

type getSkillParams struct {
	mcp.ParamsBase
	URI string `json:"uri"`
}

type resourceManifestEntry struct {
	URI    string `json:"uri"`
	Digest string `json:"digest"`
	Size   int64  `json:"size"`
}

type skillEntry struct {
	URI         string                  `json:"uri"`
	Frontmatter map[string]any          `json:"frontmatter"`
	Resources   []resourceManifestEntry `json:"resources"`
}

type listSkillsResult struct {
	mcp.ResultBase
	ResultType string       `json:"resultType"`
	Skills     []skillEntry `json:"skills"`
	TTLms      int64        `json:"ttlMs"`
	CacheScope string       `json:"cacheScope"`
}

type getSkillResult struct {
	mcp.ResultBase
	ResultType string     `json:"resultType"`
	Skill      skillEntry `json:"skill"`
	TTLms      int64      `json:"ttlMs"`
	CacheScope string     `json:"cacheScope"`
}

// Attach registers SEP-2640 skills/list, skills/get, and skill:// resources on
// server. rootFS must be the skills tree (content/), not the embed root that
// wraps it. Call after creating the server with ExtensionSettings in
// ServerCapabilities.
func Attach(server *mcp.Server, rootFS fs.FS) error {
	if server == nil {
		return fmt.Errorf("skills: server is nil")
	}
	catalog, err := LoadCatalog(rootFS)
	if err != nil {
		return err
	}
	if err := mcp.AddReceivingCustomMethod(server, "skills/list",
		func(_ context.Context, _ *mcp.ServerSession, params *listSkillsParams) (*listSkillsResult, error) {
			if params != nil && params.Cursor != "" {
				return nil, invalidParams("pagination cursor is not supported")
			}
			entries := make([]skillEntry, 0, len(catalog.skills))
			for i := range catalog.skills {
				entries = append(entries, toSkillEntry(&catalog.skills[i]))
			}
			return &listSkillsResult{
				ResultType: "complete",
				Skills:     entries,
				TTLms:      skillIndexTTLMs,
				CacheScope: skillCacheScope,
			}, nil
		}); err != nil {
		return err
	}
	if err := mcp.AddReceivingCustomMethod(server, "skills/get",
		func(_ context.Context, _ *mcp.ServerSession, params *getSkillParams) (*getSkillResult, error) {
			if params == nil || strings.TrimSpace(params.URI) == "" {
				return nil, invalidParams("uri is required")
			}
			skill, err := skillFromURI(catalog, params.URI)
			if err != nil {
				return nil, err
			}
			return &getSkillResult{
				ResultType: "complete",
				Skill:      toSkillEntry(skill),
				TTLms:      skillIndexTTLMs,
				CacheScope: skillCacheScope,
			}, nil
		}); err != nil {
		return err
	}
	for i := range catalog.skills {
		skill := &catalog.skills[i]
		for j := range skill.Files {
			file := skill.Files[j]
			resource := &mcp.Resource{
				URI:         file.URI,
				Name:        file.RelPath,
				Title:       skill.Name + "/" + file.RelPath,
				Description: skill.Description,
				MIMEType:    file.MIME,
				Size:        file.Size,
			}
			payload := file.Bytes
			mime := file.MIME
			uri := file.URI
			server.AddResource(resource, func(_ context.Context, _ *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
				return &mcp.ReadResourceResult{
					Contents: []*mcp.ResourceContents{{
						URI:      uri,
						MIMEType: mime,
						Text:     string(payload),
					}},
				}, nil
			})
		}
	}
	return nil
}

// SubContent returns the embedded content/ subtree for Attach.
func SubContent(embedded fs.FS) (fs.FS, error) {
	return fs.Sub(embedded, "content")
}

func toSkillEntry(skill *Skill) skillEntry {
	resources := make([]resourceManifestEntry, 0, len(skill.Files))
	for _, file := range skill.Files {
		resources = append(resources, resourceManifestEntry{
			URI:    file.URI,
			Digest: file.Digest,
			Size:   file.Size,
		})
	}
	frontmatter := make(map[string]any, len(skill.Frontmatter))
	for key, value := range skill.Frontmatter {
		frontmatter[key] = value
	}
	return skillEntry{
		URI:         skillURI(skill.Name, "SKILL.md"),
		Frontmatter: frontmatter,
		Resources:   resources,
	}
}

func skillFromURI(catalog *Catalog, uri string) (*Skill, error) {
	if file, ok := catalog.File(uri); ok {
		name := strings.TrimPrefix(file.URI, skillScheme+"://")
		if slash := strings.IndexByte(name, '/'); slash >= 0 {
			name = name[:slash]
		}
		if skill, ok := catalog.Skill(name); ok {
			return skill, nil
		}
	}
	// Allow skills/get with the skill root SKILL.md URI only.
	const prefix = skillScheme + "://"
	if !strings.HasPrefix(uri, prefix) {
		return nil, invalidParams("unknown skill uri")
	}
	rest := strings.TrimPrefix(uri, prefix)
	name, pathPart, ok := strings.Cut(rest, "/")
	if !ok || pathPart != "SKILL.md" {
		return nil, invalidParams("unknown skill uri")
	}
	skill, found := catalog.Skill(name)
	if !found {
		return nil, invalidParams("unknown skill uri")
	}
	return skill, nil
}

func invalidParams(message string) error {
	data, _ := json.Marshal(map[string]string{"message": message})
	return &jsonrpc.Error{
		Code:    -32602,
		Message: message,
		Data:    json.RawMessage(data),
	}
}
