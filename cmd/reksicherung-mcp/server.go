package main

import (
	"fmt"
	"io"
	"log/slog"

	"github.com/1k-off/reksicherung/internal/reksicherung/mcp/reksicherung"
	"github.com/1k-off/reksicherung/internal/reksicherung/mcp/skills"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const serverInstructions = `Reksicherung high-level MCP. Before multi-step work, discover skills with skills/list and load SKILL.md via resources/read (Skills over MCP). Follow reksicherung-restore-check for restore verification using the provider MCP servers (gobackup/restic/sqlserver/mysql). The restore_check tool is the durable high-level API; when no durable service is wired it returns unavailable — do not invent PASS.`

func newMCPServer() (*mcp.Server, error) {
	caps := &mcp.ServerCapabilities{}
	caps.AddExtension(skills.ExtensionID(), skills.ExtensionSettings())
	server := reksicherung.NewServer(nil, &mcp.ServerOptions{
		Instructions: serverInstructions,
		Capabilities: caps,
		Logger:       slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	root, err := skills.SubContent(skills.Content)
	if err != nil {
		return nil, fmt.Errorf("skills content: %w", err)
	}
	if err := skills.Attach(server, root); err != nil {
		return nil, fmt.Errorf("attach skills: %w", err)
	}
	return server, nil
}
