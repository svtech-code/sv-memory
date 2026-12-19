package config

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func mkMarker(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, ProjectMarkerDir), 0755); err != nil {
		t.Fatal(err)
	}
}

func TestIsDeniedProjectPath(t *testing.T) {
	fakeHome := t.TempDir()
	t.Setenv("HOME", fakeHome)
	t.Setenv("USERPROFILE", fakeHome)

	denied := []string{
		"",
		string(filepath.Separator),
		fakeHome,
		os.TempDir(),
		filepath.Join(fakeHome, ".config"),
		filepath.Join(fakeHome, ".config", "sv-memory"),
		filepath.Join(fakeHome, ".config", "codexbar", "probe"),
	}
	for _, p := range denied {
		if !IsDeniedProjectPath(p) {
			t.Errorf("IsDeniedProjectPath(%q) = false, want true", p)
		}
	}

	allowed := []string{
		filepath.Join(fakeHome, "work", "proj"),
		filepath.Join(fakeHome, ".configs-not-config"),
		t.TempDir(), // temp subdirectory (scratch/test project) stays allowed
	}
	for _, p := range allowed {
		if IsDeniedProjectPath(p) {
			t.Errorf("IsDeniedProjectPath(%q) = true, want false", p)
		}
	}
}

func TestIsProjectInitialized(t *testing.T) {
	fakeHome := t.TempDir()
	t.Setenv("HOME", fakeHome)
	t.Setenv("USERPROFILE", fakeHome)

	proj := filepath.Join(fakeHome, "work", "proj")
	if err := os.MkdirAll(proj, 0755); err != nil {
		t.Fatal(err)
	}
	if IsProjectInitialized(proj) {
		t.Fatal("project without marker must not be initialized")
	}

	// A plain file named .sv-memory is not a marker.
	if err := os.WriteFile(filepath.Join(proj, ProjectMarkerDir), nil, 0644); err != nil {
		t.Fatal(err)
	}
	if IsProjectInitialized(proj) {
		t.Fatal("a .sv-memory file must not count as the marker directory")
	}
	if err := os.Remove(filepath.Join(proj, ProjectMarkerDir)); err != nil {
		t.Fatal(err)
	}

	mkMarker(t, proj)
	if !IsProjectInitialized(proj) {
		t.Fatal("project with .sv-memory/ must be initialized")
	}

	// A stray marker in $HOME or ~/.config never activates sv-memory.
	mkMarker(t, fakeHome)
	if IsProjectInitialized(fakeHome) {
		t.Fatal("$HOME must never be an initialized project")
	}
	cfgProbe := filepath.Join(fakeHome, ".config", "codexbar")
	mkMarker(t, cfgProbe)
	if IsProjectInitialized(cfgProbe) {
		t.Fatal("~/.config/** must never be an initialized project")
	}
}

func TestLoadConfigInitGating(t *testing.T) {
	fakeHome := t.TempDir()
	t.Setenv("HOME", fakeHome)
	t.Setenv("USERPROFILE", fakeHome)
	t.Setenv(RequireInitEnv, "")

	// Uninitialized non-git directory: legacy path, inactive.
	scratch := filepath.Join(fakeHome, "scratch")
	if err := os.MkdirAll(scratch, 0755); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadConfig(scratch)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Initialized || cfg.Active() {
		t.Fatalf("uninitialized dir must be inactive: initialized=%v active=%v", cfg.Initialized, cfg.Active())
	}
	if !cfg.Settings.RequireInit {
		t.Fatal("require_init must default to true")
	}

	// Env override restores legacy behavior.
	t.Setenv(RequireInitEnv, "0")
	cfg, err = LoadConfig(scratch)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Settings.RequireInit || !cfg.Active() {
		t.Fatalf("SV_MEMORY_REQUIRE_INIT=0 must disable gating: require=%v active=%v", cfg.Settings.RequireInit, cfg.Active())
	}
	t.Setenv(RequireInitEnv, "")

	// $HOME itself is never active even with a stray marker.
	mkMarker(t, fakeHome)
	cfg, err = LoadConfig(fakeHome)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Active() {
		t.Fatal("$HOME must stay dormant")
	}
}

func TestLoadConfigNonGitAncestorResolution(t *testing.T) {
	fakeHome := t.TempDir()
	t.Setenv("HOME", fakeHome)
	t.Setenv("USERPROFILE", fakeHome)

	proj := filepath.Join(fakeHome, "work", "nogit")
	deep := filepath.Join(proj, "src", "pkg")
	if err := os.MkdirAll(deep, 0755); err != nil {
		t.Fatal(err)
	}
	mkMarker(t, proj)

	cfg, err := LoadConfig(deep)
	if err != nil {
		t.Fatal(err)
	}
	if canonicalPath(cfg.ProjPath) != canonicalPath(proj) {
		t.Fatalf("expected subdir to resolve to initialized ancestor %s, got %s", proj, cfg.ProjPath)
	}
	if !cfg.Initialized || !cfg.Active() {
		t.Fatal("initialized ancestor must be active")
	}
}

func TestLoadConfigGitRootStable(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}
	fakeHome := t.TempDir()
	t.Setenv("HOME", fakeHome)
	t.Setenv("USERPROFILE", fakeHome)

	repo := filepath.Join(fakeHome, "work", "repo")
	sub := filepath.Join(repo, "svc")
	if err := os.MkdirAll(sub, 0755); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("git", "-C", repo, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	// Marker in a subdirectory does not move the project away from the git root.
	mkMarker(t, sub)

	cfg, err := LoadConfig(sub)
	if err != nil {
		t.Fatal(err)
	}
	if canonicalPath(cfg.ProjPath) != canonicalPath(repo) {
		t.Fatalf("git project must stay at toplevel %s, got %s", repo, cfg.ProjPath)
	}
	if cfg.Initialized {
		t.Fatal("git root without marker must not be initialized")
	}

	mkMarker(t, repo)
	cfg, err = LoadConfig(sub)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Initialized {
		t.Fatal("git root with marker must be initialized")
	}
	if cfg.ProjectID != GenerateProjectID(cfg.ProjPath) {
		t.Fatal("ProjectID must remain derived from the git toplevel")
	}
}

func TestConfigActiveNil(t *testing.T) {
	var c *Config
	if c.Active() {
		t.Fatal("nil config must be inactive")
	}
	if !(&Config{Settings: Settings{RequireInit: false}}).Active() {
		t.Fatal("require_init=false must activate any project")
	}
}

func TestConfigActiveDisabledByEnv(t *testing.T) {
	cfg := &Config{Initialized: true, Settings: Settings{RequireInit: true}}
	if !cfg.Active() {
		t.Fatal("initialized config must be active by default")
	}
	t.Setenv(DisabledEnv, "1")
	if cfg.Active() {
		t.Fatal("SV_MEMORY_DISABLED=1 must deactivate even initialized config")
	}
	t.Setenv(DisabledEnv, "0")
	if !cfg.Active() {
		t.Fatal("SV_MEMORY_DISABLED=0 must keep initialized config active")
	}
}
