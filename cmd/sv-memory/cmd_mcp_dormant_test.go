package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/svtech-code/sv-memory/internal/config"
)

func TestResolveMCPWorkdirPrecedence(t *testing.T) {
	t.Setenv("SV_MEMORY_PROJECT_DIR", "/from/env")

	if got, err := resolveMCPWorkdir("/from/flag"); err != nil || got != "/from/flag" {
		t.Fatalf("flag must win over env and cwd: got=%q err=%v", got, err)
	}

	if got, err := resolveMCPWorkdir("  "); err != nil || got != "/from/env" {
		t.Fatalf("env must win over cwd when flag is empty: got=%q err=%v", got, err)
	}

	t.Setenv("SV_MEMORY_PROJECT_DIR", "")
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if got, err := resolveMCPWorkdir(""); err != nil || got != cwd {
		t.Fatalf("expected cwd %q, got %q (err=%v)", cwd, got, err)
	}
}

func TestMCPCwdUninitializedRemainsDormantWithNoDB(t *testing.T) {
	fakeHome := t.TempDir()
	t.Setenv("HOME", fakeHome)
	t.Setenv("USERPROFILE", fakeHome)
	t.Setenv(config.RequireInitEnv, "")

	uninitDir := filepath.Join(fakeHome, "probe-dir")
	if err := os.MkdirAll(uninitDir, 0755); err != nil {
		t.Fatal(err)
	}

	cfg, err := config.LoadConfig(uninitDir)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Active() {
		t.Fatal("expected uninitialized probe-dir to be dormant")
	}
	// LoadConfig alone does not create storage.db; dormant mcpCmd exits into
	// StartDormantServer before db.NewDBPool is called.
	if _, statErr := os.Stat(filepath.Join(fakeHome, ".config", "sv-memory", "storage.db")); !os.IsNotExist(statErr) {
		t.Fatalf("storage.db must not be created for dormant workspace, stat err=%v", statErr)
	}
}
