package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStripComments(t *testing.T) {
	input := `{
		// This is a comment
		"key": "value", /* block comment */
		"other": "val"
	}`

	cleaned := stripComments(input)
	var data map[string]interface{}
	err := json.Unmarshal([]byte(cleaned), &data)
	if err != nil {
		t.Fatalf("failed to parse cleaned JSON: %v", err)
	}

	if data["key"] != "value" {
		t.Errorf("expected key to be value, got %v", data["key"])
	}
	if data["other"] != "val" {
		t.Errorf("expected other to be val, got %v", data["other"])
	}
}

func TestConfigureClaude(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "sv-mem-claude-test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	configPath := filepath.Join(tempDir, "claude_desktop_config.json")
	execPath := "/usr/local/bin/sv-memory"

	// Test 1: File does not exist (should create it)
	err = configureClaude(configPath, execPath)
	if err != nil {
		t.Fatalf("expected configureClaude to succeed on empty file: %v", err)
	}

	content, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("failed to read created config: %v", err)
	}

	var data map[string]interface{}
	_ = json.Unmarshal(content, &data)

	mcpServers, exists := data["mcpServers"].(map[string]interface{})
	if !exists {
		t.Fatal("expected mcpServers key to exist in config")
	}

	svMem, exists := mcpServers["sv-memory"].(map[string]interface{})
	if !exists {
		t.Fatal("expected sv-memory server entry to exist")
	}

	if svMem["command"] != execPath {
		t.Errorf("expected command path to be %s, got %v", execPath, svMem["command"])
	}

	// Test 2: File exists with other config (should preserve and merge)
	existingContent := `{
		"mcpServers": {
			"other-server": {
				"command": "node",
				"args": ["other.js"]
			}
		}
	}`
	err = os.WriteFile(configPath, []byte(existingContent), 0644)
	if err != nil {
		t.Fatalf("failed writing mockup config: %v", err)
	}

	err = configureClaude(configPath, execPath)
	if err != nil {
		t.Fatalf("expected configureClaude to succeed: %v", err)
	}

	content, err = os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("failed to read config: %v", err)
	}

	var mergedData map[string]interface{}
	_ = json.Unmarshal(content, &mergedData)

	mergedMCPServers := mergedData["mcpServers"].(map[string]interface{})
	if len(mergedMCPServers) != 2 {
		t.Errorf("expected 2 servers registered, got %d", len(mergedMCPServers))
	}

	if _, exists := mergedMCPServers["other-server"]; !exists {
		t.Error("expected original 'other-server' configuration to be preserved")
	}
	if _, exists := mergedMCPServers["sv-memory"]; !exists {
		t.Error("expected 'sv-memory' configuration to be injected")
	}
}

func TestConfigureCodex(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "sv-mem-codex-test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	configPath := filepath.Join(tempDir, "config.toml")
	execPath := "/usr/local/bin/sv-memory"

	// Test 1: File does not exist
	err = configureCodex(configPath, execPath, "")
	if err != nil {
		t.Fatalf("expected configureCodex to succeed on empty file: %v", err)
	}

	content, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("failed to read created config: %v", err)
	}

	expectedStr := "[mcp_servers.sv-memory]\ncommand = \"/usr/local/bin/sv-memory\"\nargs = [\"mcp\"]\n"
	if string(content) != "\n"+expectedStr {
		t.Errorf("expected:\n%q\ngot:\n%q", "\n"+expectedStr, string(content))
	}

	// Test 2: File exists (should update block)
	existingContent := `[other_block]
option = true

[mcp_servers.sv-memory]
command = "/old/path"
args = ["mcp"]
`
	err = os.WriteFile(configPath, []byte(existingContent), 0644)
	if err != nil {
		t.Fatalf("failed writing mockup config: %v", err)
	}

	err = configureCodex(configPath, execPath, "")
	if err != nil {
		t.Fatalf("expected configureCodex to succeed: %v", err)
	}

	content, err = os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("failed to read config: %v", err)
	}

	expectedUpdated := `[other_block]
option = true

[mcp_servers.sv-memory]
command = "/usr/local/bin/sv-memory"
args = ["mcp"]
`
	if string(content) != expectedUpdated {
		t.Errorf("expected:\n%q\ngot:\n%q", expectedUpdated, string(content))
	}
}

func TestWriteMCPServersFileRejectsMalformedJSON(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "mcp.json")
	bad := `{"mcpServers": [`
	if err := os.WriteFile(cfgPath, []byte(bad), 0644); err != nil {
		t.Fatal(err)
	}
	if err := writeMCPServersFile(cfgPath, "/usr/local/bin/sv-memory"); err == nil {
		t.Fatal("expected error for malformed JSON")
	}
	after, err := os.ReadFile(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != bad {
		t.Errorf("malformed file was overwritten: got %q, want %q", string(after), bad)
	}
}

func TestResolveConfigPathCodexAndIsGlobalMCPConfigured(t *testing.T) {
	fakeHome := t.TempDir()
	t.Setenv("HOME", fakeHome)
	t.Setenv("USERPROFILE", fakeHome)

	wantCodex := filepath.Join(fakeHome, ".codex", "config.toml")
	if got := resolveConfigPath("codex"); got != wantCodex {
		t.Errorf("resolveConfigPath(codex) = %q, want %q", got, wantCodex)
	}

	if ok, _ := IsGlobalMCPConfigured("codex"); ok {
		t.Error("expected codex not configured initially")
	}
	if err := configureCodex(wantCodex, "/usr/local/bin/sv-memory", ""); err != nil {
		t.Fatalf("configureCodex failed: %v", err)
	}
	if ok, p := IsGlobalMCPConfigured("codex"); !ok || p != wantCodex {
		t.Errorf("expected codex configured at %s, got ok=%v path=%s", wantCodex, ok, p)
	}
}

func TestProjectLocalConfigsIncludeProjectFlag(t *testing.T) {
	proj := t.TempDir()
	execPath := "/usr/local/bin/sv-memory"
	cleanProj := filepath.Clean(proj)

	cursorPath, err := ConfigureCursor(proj, execPath)
	if err != nil {
		t.Fatalf("ConfigureCursor: %v", err)
	}
	piPath, err := ConfigurePi(proj, execPath)
	if err != nil {
		t.Fatalf("ConfigurePi: %v", err)
	}
	codexPath, err := ConfigureCodex(proj, execPath)
	if err != nil {
		t.Fatalf("ConfigureCodex: %v", err)
	}

	for _, p := range []string{cursorPath, piPath} {
		b, rErr := os.ReadFile(p)
		if rErr != nil {
			t.Fatalf("read %s: %v", p, rErr)
		}
		var parsed struct {
			MCPServers map[string]struct {
				Args []string `json:"args"`
			} `json:"mcpServers"`
		}
		if uErr := json.Unmarshal(b, &parsed); uErr != nil {
			t.Fatalf("unmarshal %s: %v", p, uErr)
		}
		args := parsed.MCPServers["sv-memory"].Args
		if len(args) != 3 || args[0] != "mcp" || args[1] != "--project" || args[2] != cleanProj {
			t.Errorf("%s: expected args [mcp --project %q], got %v", p, cleanProj, args)
		}
	}

	b, rErr := os.ReadFile(codexPath)
	if rErr != nil {
		t.Fatalf("read %s: %v", codexPath, rErr)
	}
	wantArgs := fmt.Sprintf(`args = ["mcp", "--project", %q]`, cleanProj)
	if !strings.Contains(string(b), wantArgs) {
		t.Errorf("expected %s to contain %s, got:\n%s", codexPath, wantArgs, string(b))
	}
}

func TestConfigureZed(t *testing.T) {
	execPath := "/usr/local/bin/sv-memory"

	// 1. Fresh settings.json creates context_servers["sv-memory"] and no mcp_servers key.
	freshDir := t.TempDir()
	freshPath := filepath.Join(freshDir, "settings.json")
	if err := configureZed(freshPath, execPath); err != nil {
		t.Fatalf("configureZed fresh failed: %v", err)
	}
	rawFresh, err := os.ReadFile(freshPath)
	if err != nil {
		t.Fatalf("read fresh: %v", err)
	}
	var parsedFresh map[string]interface{}
	if uErr := json.Unmarshal(rawFresh, &parsedFresh); uErr != nil {
		t.Fatalf("unmarshal fresh: %v", uErr)
	}
	if _, hasLegacy := parsedFresh["mcp_servers"]; hasLegacy {
		t.Errorf("expected no mcp_servers key in fresh config")
	}
	ctxFresh, hasCtx := parsedFresh["context_servers"].(map[string]interface{})
	if !hasCtx {
		t.Fatalf("expected context_servers map, got %T", parsedFresh["context_servers"])
	}
	svFresh, hasSV := ctxFresh["sv-memory"].(map[string]interface{})
	if !hasSV {
		t.Fatalf("expected context_servers.sv-memory, got %T", ctxFresh["sv-memory"])
	}
	if svFresh["command"] != execPath {
		t.Errorf("expected command %q, got %v", execPath, svFresh["command"])
	}
	argsFresh, isArgsSlice := svFresh["args"].([]interface{})
	if !isArgsSlice || len(argsFresh) != 1 || argsFresh[0] != "mcp" {
		t.Errorf("expected args [mcp], got %v", svFresh["args"])
	}

	// 2. Existing JSONC with context_servers.other and legacy mcp_servers["sv-memory"] deletes empty mcp_servers.
	jsoncDir := t.TempDir()
	jsoncPath := filepath.Join(jsoncDir, "settings.json")
	jsoncBody := `{
		// Zed comment
		"context_servers": {"other": {"command": "node", "args": ["other.js"]}},
		"mcp_servers": {"sv-memory": {"command": "/old/sv-memory", "args": ["mcp"]}}
	}`
	if wErr := os.WriteFile(jsoncPath, []byte(jsoncBody), 0644); wErr != nil {
		t.Fatal(wErr)
	}
	if cErr := configureZed(jsoncPath, execPath); cErr != nil {
		t.Fatalf("configureZed JSONC failed: %v", cErr)
	}
	rawJSONC, rErr := os.ReadFile(jsoncPath)
	if rErr != nil {
		t.Fatal(rErr)
	}
	var parsedJSONC map[string]interface{}
	if uErr := json.Unmarshal(rawJSONC, &parsedJSONC); uErr != nil {
		t.Fatalf("unmarshal JSONC: %v", uErr)
	}
	if _, hasLegacy := parsedJSONC["mcp_servers"]; hasLegacy {
		t.Errorf("expected empty legacy mcp_servers key to be deleted")
	}
	ctxJSONC, _ := parsedJSONC["context_servers"].(map[string]interface{})
	if _, hasOther := ctxJSONC["other"]; !hasOther {
		t.Errorf("expected existing context_servers.other preserved")
	}
	if _, hasNewSV := ctxJSONC["sv-memory"]; !hasNewSV {
		t.Errorf("expected context_servers.sv-memory added")
	}

	// 3. Legacy mcp_servers with both sv-memory and another entry deletes only sv-memory.
	partialDir := t.TempDir()
	partialPath := filepath.Join(partialDir, "settings.json")
	partialBody := `{"mcp_servers": {"sv-memory": {"command": "/old"}, "another": {"command": "foo"}}}`
	if wErr := os.WriteFile(partialPath, []byte(partialBody), 0644); wErr != nil {
		t.Fatal(wErr)
	}
	if cErr := configureZed(partialPath, execPath); cErr != nil {
		t.Fatalf("configureZed partial failed: %v", cErr)
	}
	rawPartial, rErr := os.ReadFile(partialPath)
	if rErr != nil {
		t.Fatal(rErr)
	}
	var parsedPartial map[string]interface{}
	if uErr := json.Unmarshal(rawPartial, &parsedPartial); uErr != nil {
		t.Fatalf("unmarshal partial: %v", uErr)
	}
	legacyPartial, hasLegacyPartial := parsedPartial["mcp_servers"].(map[string]interface{})
	if !hasLegacyPartial {
		t.Fatalf("expected non-empty mcp_servers preserved")
	}
	if _, hasOldSV := legacyPartial["sv-memory"]; hasOldSV {
		t.Errorf("expected legacy mcp_servers.sv-memory deleted")
	}
	if _, hasAnother := legacyPartial["another"]; !hasAnother {
		t.Errorf("expected mcp_servers.another preserved")
	}

	// 4. Malformed JSON returns an error without overwriting.
	badPath := filepath.Join(t.TempDir(), "bad.json")
	badBody := `{"context_servers": { broken`
	if wErr := os.WriteFile(badPath, []byte(badBody), 0644); wErr != nil {
		t.Fatal(wErr)
	}
	if cErr := configureZed(badPath, execPath); cErr == nil {
		t.Fatal("expected error on malformed JSON")
	}
	afterBad, rErr := os.ReadFile(badPath)
	if rErr != nil {
		t.Fatal(rErr)
	}
	if string(afterBad) != badBody {
		t.Errorf("malformed file overwritten: got %q, want %q", string(afterBad), badBody)
	}
}
