package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/svtech-code/sv-memory/internal/config"
	"github.com/svtech-code/sv-memory/internal/db"
	"github.com/svtech-code/sv-memory/internal/memory"
)

func setupAgyTestWorkspace(t *testing.T) (string, *config.Config) {
	t.Helper()
	fakeHome := t.TempDir()
	t.Setenv("HOME", fakeHome)
	t.Setenv("USERPROFILE", fakeHome)
	ws := t.TempDir()
	svDir := filepath.Join(ws, ".sv-memory")
	if err := os.MkdirAll(svDir, 0755); err != nil {
		t.Fatalf("mkdir .sv-memory: %v", err)
	}
	cfg, err := config.LoadConfig(ws)
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	database, err := db.InitDB(cfg.DBPath)
	if err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	defer database.Close()
	if err := db.RegisterProject(database, cfg.ProjectID, "test-proj", ws); err != nil {
		t.Fatalf("RegisterProject: %v", err)
	}
	return ws, cfg
}

func TestRunAgyPreToolStrictReadFileAndAllowSubsequent(t *testing.T) {
	ws, _ := setupAgyTestWorkspace(t)
	convID := "conv-strict-" + t.Name()
	t.Cleanup(func() {
		_ = os.Remove(agyStatePath(".sv-memory-agy-strict-", convID, ws))
	})

	payload, _ := json.Marshal(map[string]interface{}{
		"conversationId": convID,
		"workspacePaths": []string{ws},
		"toolCall":       map[string]string{"name": "read_file"},
	})

	// First read_file must deny with graph-first guidance.
	var out1 bytes.Buffer
	if err := runAgyPreTool(bytes.NewReader(payload), &out1, true); err != nil {
		t.Fatalf("runAgyPreTool #1: %v", err)
	}
	var resp1 agyPreToolResponse
	if err := json.Unmarshal(out1.Bytes(), &resp1); err != nil {
		t.Fatalf("unmarshal #1: %v (raw=%q)", err, out1.String())
	}
	if resp1.Decision != "deny" {
		t.Fatalf("expected deny on first read_file, got %q", resp1.Decision)
	}
	if !strings.Contains(resp1.Reason, "sv_graph_explore") {
		t.Errorf("expected sv_graph_explore guidance in reason, got %q", resp1.Reason)
	}

	// Second read_file in same conversation must allow.
	var out2 bytes.Buffer
	if err := runAgyPreTool(bytes.NewReader(payload), &out2, true); err != nil {
		t.Fatalf("runAgyPreTool #2: %v", err)
	}
	var resp2 agyPreToolResponse
	if err := json.Unmarshal(out2.Bytes(), &resp2); err != nil {
		t.Fatalf("unmarshal #2: %v", err)
	}
	if resp2.Decision != "allow" {
		t.Fatalf("expected allow on second read_file, got %q", resp2.Decision)
	}
}

func TestRunAgyPreToolStrictDisableAndFailOpen(t *testing.T) {
	t.Setenv("SV_MEMORY_STRICT_DISABLE", "1")
	var out bytes.Buffer
	if err := runAgyPreTool(strings.NewReader(`{"toolCall":{"name":"read_file"}}`), &out, true); err != nil {
		t.Fatalf("runAgyPreTool: %v", err)
	}
	if !strings.Contains(out.String(), `"decision":"allow"`) {
		t.Errorf("expected allow when SV_MEMORY_STRICT_DISABLE is set, got %s", out.String())
	}
}

func TestRunAgyPreInvocationActiveSessionStillInjectsConventions(t *testing.T) {
	ws, cfg := setupAgyTestWorkspace(t)
	convID := "conv-active-" + t.Name()
	t.Cleanup(func() {
		_ = os.Remove(agyStatePath(".sv-memory-agy-boot-", convID, ws))
	})

	// Seed a pinned standard and a pre-existing active session (simulating a
	// previous conversation that ended without SessionEnd).
	database, err := db.InitDB(cfg.DBPath)
	if err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	if _, err := memory.StartSession(database, cfg.ProjectID, "prev", ws); err != nil {
		t.Fatalf("StartSession: %v", err)
	}
	if _, err := memory.SaveMemory(database, &memory.Memory{
		ProjectID: cfg.ProjectID,
		Category:  "standard",
		What:      "Always use Go-first MCP solutions",
		Why:       "Cross-client consistency",
		Learned:   "Keep logic inside the Go binary.",
		Pinned:    true,
	}); err != nil {
		t.Fatalf("SaveMemory: %v", err)
	}
	database.Close()

	payload, _ := json.Marshal(map[string]interface{}{
		"conversationId": convID,
		"workspacePaths": []string{ws},
		"invocationNum":  1,
	})

	var out bytes.Buffer
	if err := runAgyPreInvocation(bytes.NewReader(payload), &out); err != nil {
		t.Fatalf("runAgyPreInvocation: %v", err)
	}
	var resp agyPreInvocationResponse
	if err := json.Unmarshal(out.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal: %v (raw=%q)", err, out.String())
	}
	if len(resp.InjectSteps) != 1 || resp.InjectSteps[0].SystemMessage == nil {
		t.Fatalf("expected 1 systemMessage injectStep, got %+v", resp.InjectSteps)
	}
	text := resp.InjectSteps[0].SystemMessage.SystemMessage
	if !strings.Contains(text, "Always use Go-first MCP solutions") {
		t.Errorf("expected conventions digest in systemMessage even with active session, got:\n%s", text)
	}
	if strings.Contains(out.String(), "ephemeralMessage") {
		t.Errorf("must use systemMessage instead of deprecated ephemeralMessage")
	}
}

func TestRunAgyPreInvocationStartsSessionAndPeriodicNudge(t *testing.T) {
	ws, cfg := setupAgyTestWorkspace(t)
	convID := "conv-new-" + t.Name()
	t.Cleanup(func() {
		_ = os.Remove(agyStatePath(".sv-memory-agy-boot-", convID, ws))
	})

	// First invocation: no active session -> starts one and emits systemMessage.
	p1, _ := json.Marshal(map[string]interface{}{
		"conversationId": convID,
		"workspacePaths": []string{ws},
		"invocationNum":  1,
	})
	var out1 bytes.Buffer
	if err := runAgyPreInvocation(bytes.NewReader(p1), &out1); err != nil {
		t.Fatalf("runAgyPreInvocation #1: %v", err)
	}
	var resp1 agyPreInvocationResponse
	if err := json.Unmarshal(out1.Bytes(), &resp1); err != nil {
		t.Fatalf("unmarshal #1: %v", err)
	}
	if len(resp1.InjectSteps) != 1 || resp1.InjectSteps[0].SystemMessage == nil {
		t.Fatalf("expected systemMessage on first invocation, got %+v", resp1.InjectSteps)
	}

	// Second invocation (invocationNum=8) with an active change -> periodic nudge.
	database, err := db.InitDB(cfg.DBPath)
	if err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	if _, err := memory.CreateChange(database, cfg.ProjectID, "demo-change", "Demo", "why", "where", "- [ ] task", "what", ""); err != nil {
		t.Fatalf("CreateChange: %v", err)
	}
	database.Close()

	p2, _ := json.Marshal(map[string]interface{}{
		"conversationId": convID,
		"workspacePaths": []string{ws},
		"invocationNum":  8,
	})
	var out2 bytes.Buffer
	if err := runAgyPreInvocation(bytes.NewReader(p2), &out2); err != nil {
		t.Fatalf("runAgyPreInvocation #2: %v", err)
	}
	if !strings.Contains(out2.String(), "Spec-Driven Decision Cycle") {
		t.Errorf("expected periodic spec nudge at invocationNum=8, got %s", out2.String())
	}
}

func TestRunAgyPreToolStrictBypassesExternalAndDocFiles(t *testing.T) {
	ws, _ := setupAgyTestWorkspace(t)
	outsideDir := t.TempDir()
	convID := "conv-bypass-" + t.Name()
	t.Cleanup(func() {
		_ = os.Remove(agyStatePath(".sv-memory-agy-strict-", convID, ws))
	})

	callPreTool := func(toolName string, args map[string]string) agyPreToolResponse {
		t.Helper()
		payload, _ := json.Marshal(map[string]interface{}{
			"conversationId": convID,
			"workspacePaths": []string{ws},
			"toolCall": map[string]interface{}{
				"name":      toolName,
				"arguments": args,
			},
		})
		var out bytes.Buffer
		if err := runAgyPreTool(bytes.NewReader(payload), &out, true); err != nil {
			t.Fatalf("runAgyPreTool(%s): %v", toolName, err)
		}
		var resp agyPreToolResponse
		if err := json.Unmarshal(out.Bytes(), &resp); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		return resp
	}

	// 1. External file outside workspace must be allowed without consuming strict flag.
	if resp := callPreTool("read_file", map[string]string{"Path": filepath.Join(outsideDir, "sv_mem_get.json")}); resp.Decision != "allow" {
		t.Fatalf("expected external file to be allowed, got %q", resp.Decision)
	}

	// 2. Non-code doc/config file inside workspace must be allowed without consuming strict flag.
	if resp := callPreTool("read_file", map[string]string{"Path": filepath.Join(ws, "README.md")}); resp.Decision != "allow" {
		t.Fatalf("expected README.md to be allowed, got %q", resp.Decision)
	}
	if resp := callPreTool("read_file", map[string]string{"Path": filepath.Join(ws, "package.json")}); resp.Decision != "allow" {
		t.Fatalf("expected package.json to be allowed, got %q", resp.Decision)
	}

	// 3. First source code read inside workspace must still be denied!
	if resp := callPreTool("read_file", map[string]string{"Path": filepath.Join(ws, "internal", "app.go")}); resp.Decision != "deny" {
		t.Fatalf("expected first source read to be denied, got %q", resp.Decision)
	}

	// 4. Subsequent source code read inside workspace must be allowed.
	if resp := callPreTool("read_file", map[string]string{"Path": filepath.Join(ws, "internal", "app.go")}); resp.Decision != "allow" {
		t.Fatalf("expected second source read to be allowed, got %q", resp.Decision)
	}
}

func TestRunAgyPreToolStrictAllowsAfterGraphUsedAndResetsOnNewConversation(t *testing.T) {
	ws, _ := setupAgyTestWorkspace(t)
	conv1 := "conv-graph-ok-" + t.Name()
	conv2 := "conv-new-reset-" + t.Name()
	t.Cleanup(func() {
		config.ClearGraphUsedMarker(ws)
		_ = os.Remove(agyStatePath(".sv-memory-agy-strict-", conv1, ws))
		_ = os.Remove(agyStatePath(".sv-memory-agy-strict-", conv2, ws))
		_ = os.Remove(agyStatePath(".sv-memory-agy-boot-", conv2, ws))
	})

	// 1. Agent queried sv_graph_explore / sv_graph_search before reading source.
	config.TouchGraphUsedMarker(ws)

	p1, _ := json.Marshal(map[string]interface{}{
		"conversationId": conv1,
		"workspacePaths": []string{ws},
		"toolCall": map[string]interface{}{
			"name":      "read_file",
			"arguments": map[string]string{"Path": filepath.Join(ws, "internal", "app.go")},
		},
	})
	var out1 bytes.Buffer
	if err := runAgyPreTool(bytes.NewReader(p1), &out1, true); err != nil {
		t.Fatalf("runAgyPreTool #1: %v", err)
	}
	var resp1 agyPreToolResponse
	if err := json.Unmarshal(out1.Bytes(), &resp1); err != nil {
		t.Fatalf("unmarshal #1: %v", err)
	}
	if resp1.Decision != "allow" {
		t.Fatalf("expected allow when graph was recently queried, got %q", resp1.Decision)
	}

	// 2. A brand-new conversation boots via PreInvocation -> clears stale marker.
	bootPayload, _ := json.Marshal(map[string]interface{}{
		"conversationId": conv2,
		"workspacePaths": []string{ws},
		"invocationNum":  1,
	})
	var bootOut bytes.Buffer
	if err := runAgyPreInvocation(bytes.NewReader(bootPayload), &bootOut); err != nil {
		t.Fatalf("runAgyPreInvocation: %v", err)
	}

	// 3. First source read in conv2 without querying graph must still deny.
	p2, _ := json.Marshal(map[string]interface{}{
		"conversationId": conv2,
		"workspacePaths": []string{ws},
		"toolCall": map[string]interface{}{
			"name":      "read_file",
			"arguments": map[string]string{"Path": filepath.Join(ws, "internal", "app.go")},
		},
	})
	var out2 bytes.Buffer
	if err := runAgyPreTool(bytes.NewReader(p2), &out2, true); err != nil {
		t.Fatalf("runAgyPreTool #2: %v", err)
	}
	var resp2 agyPreToolResponse
	if err := json.Unmarshal(out2.Bytes(), &resp2); err != nil {
		t.Fatalf("unmarshal #2: %v", err)
	}
	if resp2.Decision != "deny" {
		t.Fatalf("expected deny on new conversation without graph query, got %q", resp2.Decision)
	}
}
