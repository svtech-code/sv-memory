package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestConfigureOpenCodeAddsInstructionsIdempotently(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "opencode.json")
	initial := `{"instructions":["CONTRIBUTING.md"],"mcp":{"servers":{"context7":{"type":"local","command":["bunx","-y","@upstash/context7-mcp"]}},"sv-memory":{"type":"local","command":["/old/sv-memory","mcp"],"enabled":true},"other":{"type":"local"}}}`
	if err := os.WriteFile(cfgPath, []byte(initial), 0644); err != nil {
		t.Fatalf("write initial: %v", err)
	}

	if err := configureOpenCode(cfgPath, "/usr/local/bin/sv-memory"); err != nil {
		t.Fatalf("configureOpenCode #1: %v", err)
	}
	if err := configureOpenCode(cfgPath, "/usr/local/bin/sv-memory"); err != nil {
		t.Fatalf("configureOpenCode #2: %v", err)
	}

	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatalf("read config: %v", err)
	}
	var parsed struct {
		Instructions []string               `json:"instructions"`
		MCP          map[string]interface{} `json:"mcp"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(parsed.Instructions) != 2 {
		t.Fatalf("expected 2 instructions (no duplicate), got %v", parsed.Instructions)
	}
	if parsed.Instructions[0] != "CONTRIBUTING.md" || parsed.Instructions[1] != ".sv-memory/conventions.md" {
		t.Errorf("unexpected instructions: %v", parsed.Instructions)
	}
	if _, ok := parsed.MCP["sv-memory"]; ok {
		t.Errorf("expected legacy top-level mcp.sv-memory entry removed")
	}
	if _, ok := parsed.MCP["other"]; !ok {
		t.Errorf("expected existing mcp.other entry preserved")
	}
	servers, ok := parsed.MCP["servers"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected mcp.servers map, got %T", parsed.MCP["servers"])
	}
	if _, hasCtx := servers["context7"]; !hasCtx {
		t.Errorf("expected existing mcp.servers.context7 entry preserved")
	}
	svEntry, ok := servers["sv-memory"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected mcp.servers.sv-memory entry, got %T", servers["sv-memory"])
	}
	if svEntry["type"] != "local" {
		t.Errorf("unexpected type: %v", svEntry["type"])
	}
	if _, hasEnabled := svEntry["enabled"]; hasEnabled {
		t.Errorf("expected no deprecated/invalid 'enabled' field in mcp.servers.sv-memory")
	}
	cmdSlice, ok := svEntry["command"].([]interface{})
	if !ok || len(cmdSlice) != 2 || cmdSlice[0] != "/usr/local/bin/sv-memory" || cmdSlice[1] != "mcp" {
		t.Errorf("unexpected command: %v", svEntry["command"])
	}
}

func TestConfigureOpenCodeSupportsJSONCCommentsAndRejectsMalformed(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "opencode.jsonc")
	jsonc := `{
		// user comment
		"instructions": ["CONTRIBUTING.md"],
		/* block comment */
		"mcp": {"other": {"type": "local"}}
	}`
	if err := os.WriteFile(cfgPath, []byte(jsonc), 0644); err != nil {
		t.Fatal(err)
	}
	if err := configureOpenCode(cfgPath, "/usr/local/bin/sv-memory"); err != nil {
		t.Fatalf("configureOpenCode on JSONC failed: %v", err)
	}
	raw, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	var parsed map[string]interface{}
	if err = json.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("expected valid JSON output: %v", err)
	}
	mcpMap, _ := parsed["mcp"].(map[string]interface{})
	if _, ok := mcpMap["other"]; !ok {
		t.Error("expected existing mcp.other preserved")
	}
	if _, ok := mcpMap["sv-memory"]; ok {
		t.Error("expected legacy mcp.sv-memory absent")
	}
	serversMap, _ := mcpMap["servers"].(map[string]interface{})
	if _, ok := serversMap["sv-memory"]; !ok {
		t.Error("expected mcp.servers.sv-memory added")
	}

	// Malformed JSON must error and NOT overwrite the file.
	malformedPath := filepath.Join(dir, "bad.json")
	malformedBody := `{"mcp": { broken`
	if err = os.WriteFile(malformedPath, []byte(malformedBody), 0644); err != nil {
		t.Fatal(err)
	}
	if err = configureOpenCode(malformedPath, "/usr/local/bin/sv-memory"); err == nil {
		t.Fatal("expected error on malformed JSON")
	}
	after, err := os.ReadFile(malformedPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != malformedBody {
		t.Errorf("malformed file was overwritten: got %q, want %q", string(after), malformedBody)
	}
}

func TestResolveConfigPathOpenCodeJSONC(t *testing.T) {
	fakeHome := t.TempDir()
	t.Setenv("HOME", fakeHome)
	t.Setenv("USERPROFILE", fakeHome)

	ocDir := filepath.Join(fakeHome, ".config", "opencode")
	if err := os.MkdirAll(ocDir, 0755); err != nil {
		t.Fatal(err)
	}
	jsoncPath := filepath.Join(ocDir, "opencode.jsonc")
	if err := os.WriteFile(jsoncPath, []byte("{}"), 0644); err != nil {
		t.Fatal(err)
	}
	if got := resolveConfigPath("opencode"); got != jsoncPath {
		t.Errorf("resolveConfigPath(opencode) = %q, want %q", got, jsoncPath)
	}
}
