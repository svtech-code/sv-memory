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
	initial := `{"instructions":["CONTRIBUTING.md"],"mcp":{"other":{"type":"local"}}}`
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
	if _, ok := parsed.MCP["sv-memory"]; !ok {
		t.Errorf("expected mcp.sv-memory entry")
	}
	if _, ok := parsed.MCP["other"]; !ok {
		t.Errorf("expected existing mcp.other entry preserved")
	}
}
