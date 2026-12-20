package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/svtech-code/sv-memory/internal/db"
	"github.com/svtech-code/sv-memory/internal/memory"
)

func TestRunClaudeSessionStartUninitializedNoop(t *testing.T) {
	fakeHome := t.TempDir()
	t.Setenv("HOME", fakeHome)
	t.Setenv("USERPROFILE", fakeHome)
	uninit := t.TempDir()
	var out bytes.Buffer
	if err := runClaudeSessionStart(&out, uninit); err != nil {
		t.Fatalf("runClaudeSessionStart: %v", err)
	}
	if out.Len() != 0 {
		t.Fatalf("expected empty output for uninitialized dir, got %q", out.String())
	}
}

func TestRunClaudeSessionStartNewAndActiveSession(t *testing.T) {
	ws, cfg := setupAgyTestWorkspace(t)

	database, err := db.InitDB(cfg.DBPath)
	if err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	if _, saveErr := memory.SaveMemory(database, &memory.Memory{
		ProjectID: cfg.ProjectID,
		Category:  "standard",
		What:      "Claude Go-first standard",
		Why:       "Zero python3 dependency",
		Learned:   "Use native Go hooks.",
		Pinned:    true,
	}); saveErr != nil {
		t.Fatalf("SaveMemory: %v", saveErr)
	}
	database.Close()

	// 1. No active session -> starts one and emits JSON with additionalContext.
	var out1 bytes.Buffer
	if runErr := runClaudeSessionStart(&out1, ws); runErr != nil {
		t.Fatalf("runClaudeSessionStart #1: %v", runErr)
	}
	var resp1 claudeSessionStartResponse
	if unmErr := json.Unmarshal(out1.Bytes(), &resp1); unmErr != nil {
		t.Fatalf("unmarshal #1: %v (raw=%q)", unmErr, out1.String())
	}
	if !strings.Contains(resp1.AdditionalContext, "auto-managed by the sv-memory hook") {
		t.Errorf("expected auto-managed header, got %q", resp1.AdditionalContext)
	}
	if !strings.Contains(resp1.AdditionalContext, "Claude Go-first standard") {
		t.Errorf("expected pinned standard in Auto-Boot bundle, got %q", resp1.AdditionalContext)
	}

	// 2. Active session already exists -> no double-start, still injects conventions.
	var out2 bytes.Buffer
	if runErr := runClaudeSessionStart(&out2, ws); runErr != nil {
		t.Fatalf("runClaudeSessionStart #2: %v", runErr)
	}
	var resp2 claudeSessionStartResponse
	if unmErr := json.Unmarshal(out2.Bytes(), &resp2); unmErr != nil {
		t.Fatalf("unmarshal #2: %v (raw=%q)", unmErr, out2.String())
	}
	if !strings.Contains(resp2.AdditionalContext, "already active") {
		t.Errorf("expected already active notice, got %q", resp2.AdditionalContext)
	}
	if !strings.Contains(resp2.AdditionalContext, "Claude Go-first standard") {
		t.Errorf("expected pinned convention digest on active session, got %q", resp2.AdditionalContext)
	}

	// Verify only 1 active session exists in DB.
	dbCheck, err := db.InitDB(cfg.DBPath)
	if err != nil {
		t.Fatalf("InitDB check: %v", err)
	}
	defer dbCheck.Close()
	if _, statErr := os.Stat(filepath.Join(ws, ".sv-memory")); statErr != nil {
		t.Fatalf("expected .sv-memory marker: %v", statErr)
	}
	active, err := memory.GetActiveSession(dbCheck, cfg.ProjectID)
	if err != nil || active == nil {
		t.Fatalf("expected active session in DB: %v", err)
	}
}
