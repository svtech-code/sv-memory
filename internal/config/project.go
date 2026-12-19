package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ProjectMarkerDir is the per-project directory created by `sv-memory init`.
// Its presence (outside denylisted locations) is what makes a directory an
// initialized sv-memory project.
const ProjectMarkerDir = ".sv-memory"

// RequireInitEnv overrides the require_init setting when set to a falsy value
// (0/false/no/off), restoring the legacy "any cwd is a project" behavior.
const RequireInitEnv = "SV_MEMORY_REQUIRE_INIT"

// DisabledEnv disables sv-memory completely (MCP enters dormant mode, hooks
// and background writers exit silently) when set to a truthy value.
const DisabledEnv = "SV_MEMORY_DISABLED"

// IsDisabledByEnv reports whether SV_MEMORY_DISABLED is set to a truthy value.
func IsDisabledByEnv() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(DisabledEnv))) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

// IsDeniedProjectPath reports whether path can never be an sv-memory project:
// the filesystem root, the user's home directory, temp roots, and anything
// under ~/.config. These locations are where general-purpose AI clients and
// background probes (usage meters, scratch shells) commonly start the MCP
// server, so they must stay dormant even if a stray .sv-memory/ exists there.
// Temp subdirectories with an explicit marker remain allowed.
func IsDeniedProjectPath(path string) bool {
	p := canonicalPath(path)
	if p == "" {
		return true
	}
	if p == string(filepath.Separator) || filepath.Dir(p) == p {
		return true
	}
	for _, denied := range deniedExactPaths() {
		if p == denied {
			return true
		}
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		cfgDir := canonicalPath(filepath.Join(home, ".config"))
		if p == cfgDir || strings.HasPrefix(p, cfgDir+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

// IsProjectInitialized reports whether path is an initialized sv-memory
// project: it contains a .sv-memory/ directory and is not denylisted.
func IsProjectInitialized(path string) bool {
	if strings.TrimSpace(path) == "" || IsDeniedProjectPath(path) {
		return false
	}
	info, err := os.Stat(filepath.Join(path, ProjectMarkerDir))
	return err == nil && info.IsDir()
}

// requireInitFromEnv returns the env override for require_init and whether
// the variable is set to a recognized value.
func requireInitFromEnv() (bool, bool) {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(RequireInitEnv))) {
	case "0", "false", "no", "off":
		return false, true
	case "1", "true", "yes", "on":
		return true, true
	default:
		return false, false
	}
}

// resolveProjectPath picks the project directory for cwd. Inside a git
// repository the project is always the git toplevel, keeping ProjectID stable
// for existing projects. Outside git it walks up to the nearest initialized,
// non-denylisted ancestor so subdirectories of a non-git project map to one
// project; when none exists it falls back to cwd (legacy behavior).
func resolveProjectPath(cwd string) (string, error) {
	if top, err := runGit(cwd, "rev-parse", "--show-toplevel"); err == nil && top != "" {
		return top, nil
	}
	abs, err := filepath.Abs(cwd)
	if err != nil {
		return cwd, fmt.Errorf("not a git repository and cannot resolve absolute path: %w", err)
	}
	for dir := abs; ; {
		if IsDeniedProjectPath(dir) {
			break
		}
		if IsProjectInitialized(dir) {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return abs, nil
}

// deniedExactPaths lists the canonical temp roots and home directory.
func deniedExactPaths() []string {
	candidates := []string{
		os.TempDir(),
		"/tmp",
		"/private/tmp",
		"/var/tmp",
		"/var/folders",
		"/private/var/folders",
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		candidates = append(candidates, home)
	}
	out := make([]string, 0, len(candidates))
	for _, c := range candidates {
		if cp := canonicalPath(c); cp != "" {
			out = append(out, cp)
		}
	}
	return out
}

// canonicalPath returns an absolute, cleaned, symlink-resolved path. When the
// path does not exist, the cleaned absolute form is returned.
func canonicalPath(path string) string {
	if strings.TrimSpace(path) == "" {
		return ""
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return ""
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		return filepath.Clean(resolved)
	}
	return filepath.Clean(abs)
}
