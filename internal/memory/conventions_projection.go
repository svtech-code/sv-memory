package memory

import (
	"bytes"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
)

const conventionsProjectionFile = "conventions.md"

// ConventionsProjectionRelPath is the repo-relative path to the projected
// conventions file, suitable for OpenCode instructions or AGENTS.md pointers.
const ConventionsProjectionRelPath = ".sv-memory/" + conventionsProjectionFile

// ConventionsProjectionPath returns the absolute path to .sv-memory/conventions.md.
func ConventionsProjectionPath(projPath string) string {
	return filepath.Join(projPath, ".sv-memory", conventionsProjectionFile)
}

// SyncConventionsProjection writes a compact, authoritative conventions digest
// to .sv-memory/conventions.md whenever the .sv-memory directory exists.
// It is a no-op if .sv-memory is absent or the file content is already current.
func SyncConventionsProjection(db *sql.DB, projectID, projPath string) error {
	if db == nil || projectID == "" || strings.TrimSpace(projPath) == "" {
		return nil
	}
	svDir := filepath.Join(projPath, ".sv-memory")
	info, err := os.Stat(svDir)
	if err != nil || !info.IsDir() {
		return nil
	}

	digest, err := GetConventionsDigest(db, projectID)
	if err != nil {
		return err
	}
	target := ConventionsProjectionPath(projPath)
	if strings.TrimSpace(digest) == "" {
		if err := os.Remove(target); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}

	content := "# sv-memory Authoritative Project Conventions\n\n" +
		"> Auto-generated from pinned memories and top standards. Apply these rules before writing code; do not ask the user to restate them.\n\n" +
		digest + "\n"

	if existing, rErr := os.ReadFile(target); rErr == nil && bytes.Equal(existing, []byte(content)) {
		return nil
	}

	tmp := target + ".tmp"
	if err := os.WriteFile(tmp, []byte(content), 0644); err != nil {
		return err
	}
	return os.Rename(tmp, target)
}
