package main

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestServerExposesSkillsAndRestoreCheck(t *testing.T) {
	server, err := newMCPServer()
	if err != nil {
		t.Fatal(err)
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "test"}, nil)
	if err := mcp.AddSendingCustomMethod[*skillsListParams, *skillsListResult](client, "skills/list"); err != nil {
		t.Fatal(err)
	}
	if err := mcp.AddSendingCustomMethod[*skillsGetParams, *skillsGetResult](client, "skills/get"); err != nil {
		t.Fatal(err)
	}
	clientTransport, serverTransport := mcp.NewInMemoryTransports()
	serverSession, err := server.Connect(context.Background(), serverTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = serverSession.Close() })
	session, err := client.Connect(context.Background(), clientTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })

	tools, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(tools.Tools) != 1 || tools.Tools[0].Name != "restore_check" {
		t.Fatalf("tools = %#v, want restore_check only", tools.Tools)
	}

	listed, err := mcp.CallCustomMethod[*skillsListParams, *skillsListResult](context.Background(), session, "skills/list", &skillsListParams{})
	if err != nil {
		t.Fatalf("skills/list: %v", err)
	}
	if listed.ResultType != "complete" || len(listed.Skills) < 7 {
		t.Fatalf("skills/list = %#v", listed)
	}

	uri := listed.Skills[0].URI
	got, err := mcp.CallCustomMethod[*skillsGetParams, *skillsGetResult](context.Background(), session, "skills/get", &skillsGetParams{URI: uri})
	if err != nil {
		t.Fatalf("skills/get: %v", err)
	}
	if got.Skill.URI != uri || len(got.Skill.Resources) == 0 {
		t.Fatalf("skills/get = %#v", got)
	}

	resource, err := session.ReadResource(context.Background(), &mcp.ReadResourceParams{URI: uri})
	if err != nil {
		t.Fatalf("resources/read: %v", err)
	}
	if len(resource.Contents) != 1 || resource.Contents[0].Text == "" {
		t.Fatalf("resources/read = %#v", resource)
	}

	caps := session.InitializeResult().Capabilities
	if caps == nil || caps.Extensions == nil {
		t.Fatal("missing server capabilities extensions")
	}
	raw, ok := caps.Extensions["io.modelcontextprotocol/skills"]
	if !ok {
		t.Fatalf("skills extension missing: %#v", caps.Extensions)
	}
	encoded, _ := json.Marshal(raw)
	if string(encoded) == "null" {
		t.Fatal("skills extension settings are null")
	}
}

type skillsListParams struct {
	mcp.ParamsBase
}

type skillsListResult struct {
	mcp.ResultBase
	ResultType string `json:"resultType"`
	Skills     []struct {
		URI       string         `json:"uri"`
		Resources []map[string]any `json:"resources"`
	} `json:"skills"`
}

type skillsGetParams struct {
	mcp.ParamsBase
	URI string `json:"uri"`
}

type skillsGetResult struct {
	mcp.ResultBase
	ResultType string `json:"resultType"`
	Skill      struct {
		URI       string           `json:"uri"`
		Resources []map[string]any `json:"resources"`
	} `json:"skill"`
}
