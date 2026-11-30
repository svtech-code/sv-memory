package memory

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/svtech-code/sv-memory/internal/db"
)

func TestSyncConventionsProjectionLifecycle(t *testing.T) {
	ws := t.TempDir()
	// No .sv-memory dir yet -> must be a clean no-op.
	dbPath := filepath.Join(t.TempDir(), "mem.db")
	database, err := db.InitDB(dbPath)
	if err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	defer database.Close()

	if err := db.RegisterProject(database, "p1", "proj", ws); err != nil {
		t.Fatalf("RegisterProject: %v", err)
	}

	if err := SyncConventionsProjection(database, "p1", ws); err != nil {
		t.Fatalf("SyncConventionsProjection without .sv-memory: %v", err)
	}
	if _, statErr := os.Stat(ConventionsProjectionPath(ws)); !os.IsNotExist(statErr) {
		t.Fatalf("expected no conventions.md when .sv-memory dir is absent")
	}

	// Create .sv-memory and save a pinned standard.
	if err := os.MkdirAll(filepath.Join(ws, ".sv-memory"), 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	mem, err := SaveMemory(database, &Memory{
		ProjectID: "p1",
		Category:  "standard",
		What:      "Use Go-first MCP solutions",
		Why:       "Portability",
		Learned:   "Keep logic in Go binary.",
		Pinned:    true,
	})
	if err != nil {
		t.Fatalf("SaveMemory: %v", err)
	}

	if err := SyncConventionsProjection(database, "p1", ws); err != nil {
		t.Fatalf("SyncConventionsProjection: %v", err)
	}
	raw, err := os.ReadFile(ConventionsProjectionPath(ws))
	if err != nil {
		t.Fatalf("ReadFile conventions.md: %v", err)
	}
	if !strings.Contains(string(raw), "Use Go-first MCP solutions") {
		t.Errorf("conventions.md missing standard title: %s", string(raw))
	}

	// Deleting the only convention removes conventions.md cleanly.
	if err := DeleteMemory(database, "p1", mem.ID, true); err != nil {
		t.Fatalf("DeleteMemory: %v", err)
	}
	if err := SyncConventionsProjection(database, "p1", ws); err != nil {
		t.Fatalf("SyncConventionsProjection after delete: %v", err)
	}
	if _, statErr := os.Stat(ConventionsProjectionPath(ws)); !os.IsNotExist(statErr) {
		t.Errorf("expected conventions.md removed when no conventions remain")
	}
}
