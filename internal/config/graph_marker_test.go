package config

import (
	"os"
	"testing"
	"time"
)

func TestGraphUsedMarkerLifecycle(t *testing.T) {
	ws := t.TempDir()
	t.Cleanup(func() { ClearGraphUsedMarker(ws) })

	if WasGraphUsedRecently(ws, 30*time.Minute) {
		t.Fatal("expected false before marker is touched")
	}
	if WasGraphUsedRecently("", 30*time.Minute) {
		t.Fatal("expected false for empty path")
	}

	TouchGraphUsedMarker(ws)
	if !WasGraphUsedRecently(ws, 30*time.Minute) {
		t.Fatal("expected true right after TouchGraphUsedMarker")
	}
	if WasGraphUsedRecently(ws, 0) {
		t.Fatal("expected false for non-positive window")
	}

	// Backdate mtime beyond window -> expired.
	old := time.Now().Add(-2 * time.Hour)
	if err := os.Chtimes(GraphUsedMarkerPath(ws), old, old); err != nil {
		t.Fatalf("Chtimes: %v", err)
	}
	if WasGraphUsedRecently(ws, 30*time.Minute) {
		t.Fatal("expected false when marker is older than window")
	}

	TouchGraphUsedMarker(ws)
	ClearGraphUsedMarker(ws)
	if WasGraphUsedRecently(ws, 30*time.Minute) {
		t.Fatal("expected false after ClearGraphUsedMarker")
	}
}
