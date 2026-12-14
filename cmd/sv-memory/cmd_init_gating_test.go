package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/svtech-code/sv-memory/internal/config"
)

func TestCLISilentCommandsNoopWhenUninitialized(t *testing.T) {
	fakeHome := t.TempDir()
	t.Setenv("HOME", fakeHome)
	t.Setenv("USERPROFILE", fakeHome)
	t.Setenv(config.RequireInitEnv, "")

	uninitDir := filepath.Join(fakeHome, "work", "uninit")
	if err := os.MkdirAll(uninitDir, 0755); err != nil {
		t.Fatal(err)
	}

	silentCmds := [][]string{
		{"session", "start"},
		{"session", "active"},
		{"session", "end"},
		{"capture", "prompt", "hello world"},
		{"capture", "--commit", "abc123", "--message", "test"},
	}
	for _, args := range silentCmds {
		if err := runCLIChdir(t, uninitDir, args...); err != nil {
			t.Fatalf("command %v must fail-open (exit 0) when uninitialized, got: %v", args, err)
		}
	}

	dbPath := filepath.Join(fakeHome, ".config", "sv-memory", "storage.db")
	if _, err := os.Stat(dbPath); !os.IsNotExist(err) {
		t.Fatalf("storage.db must not be created by silent commands in uninitialized dir (stat err=%v)", err)
	}
}

func TestCLIInteractiveCommandErrorsWhenUninitialized(t *testing.T) {
	fakeHome := t.TempDir()
	t.Setenv("HOME", fakeHome)
	t.Setenv("USERPROFILE", fakeHome)
	t.Setenv(config.RequireInitEnv, "")

	uninitDir := filepath.Join(fakeHome, "work", "uninit")
	if err := os.MkdirAll(uninitDir, 0755); err != nil {
		t.Fatal(err)
	}

	err := runCLIChdir(t, uninitDir, "stats")
	if err == nil {
		t.Fatal("expected stats to fail in uninitialized directory")
	}
	if !strings.Contains(err.Error(), "not initialized") {
		t.Fatalf("expected 'not initialized' error, got: %v", err)
	}

	dbPath := filepath.Join(fakeHome, ".config", "sv-memory", "storage.db")
	if _, statErr := os.Stat(dbPath); !os.IsNotExist(statErr) {
		t.Fatalf("storage.db must not be created when interactive command is rejected (stat err=%v)", statErr)
	}
}
