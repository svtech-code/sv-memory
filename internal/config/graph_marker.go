package config

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// GraphUsedMarkerPath returns the temp-file path recording that an agent
// recently queried the dependency graph (sv_graph_explore / sv_graph_search)
// for projPath. Hooks (such as Antigravity --strict) read this marker so
// compliant agents are not false-positive denied on a subsequent source read.
func GraphUsedMarkerPath(projPath string) string {
	canon := canonicalPath(projPath)
	if canon == "" {
		canon = filepath.Clean(projPath)
	}
	sum := sha256.Sum256([]byte(canon))
	return filepath.Join(os.TempDir(), ".sv-memory-graph-used-"+hex.EncodeToString(sum[:16]))
}

// TouchGraphUsedMarker records that the dependency graph was queried for
// projPath by creating or refreshing the marker file's modification time.
func TouchGraphUsedMarker(projPath string) {
	if strings.TrimSpace(projPath) == "" {
		return
	}
	p := GraphUsedMarkerPath(projPath)
	now := time.Now()
	if err := os.Chtimes(p, now, now); err != nil {
		_ = os.WriteFile(p, nil, 0600)
	}
}

// ClearGraphUsedMarker removes any prior graph-used marker for projPath
// (called when a new conversation boots so a previous conversation's graph
// query does not carry over).
func ClearGraphUsedMarker(projPath string) {
	if strings.TrimSpace(projPath) == "" {
		return
	}
	_ = os.Remove(GraphUsedMarkerPath(projPath))
}

// WasGraphUsedRecently reports whether the dependency graph was queried for
// projPath within the given time window.
func WasGraphUsedRecently(projPath string, window time.Duration) bool {
	if strings.TrimSpace(projPath) == "" || window <= 0 {
		return false
	}
	info, err := os.Stat(GraphUsedMarkerPath(projPath))
	if err != nil {
		return false
	}
	return time.Since(info.ModTime()) <= window
}
