package config

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestNormalizeAutoBootMode(t *testing.T) {
	cases := map[string]string{
		"":            AutoBootModeConventions,
		"conventions": AutoBootModeConventions,
		"CONVENTIONS": AutoBootModeConventions,
		"banner":      AutoBootModeBanner,
		" full ":      AutoBootModeFull,
		"full":        AutoBootModeFull,
		"unknown":     AutoBootModeConventions,
	}
	for in, want := range cases {
		if got := NormalizeAutoBootMode(in); got != want {
			t.Errorf("NormalizeAutoBootMode(%q) = %q, want %q", in, got, want)
		}
	}
	if got := DefaultSettings().AutoBootMode; got != AutoBootModeConventions {
		t.Errorf("DefaultSettings().AutoBootMode = %q, want %q", got, AutoBootModeConventions)
	}
}

func TestGenerateProjectID(t *testing.T) {
	path1 := "/path/to/project"
	path2 := "/path/to/project/"
	path3 := "/path/to/other-project"

	id1 := GenerateProjectID(path1)
	id2 := GenerateProjectID(path2)
	id3 := GenerateProjectID(path3)

	if id1 == "" {
		t.Fatal("project ID should not be empty")
	}

	if id1 != id2 {
		t.Errorf("GenerateProjectID should normalize path trailing slashes: expected %s, got %s", id1, id2)
	}

	if id1 == id3 {
		t.Errorf("different paths should produce different project IDs: path1=%s, path3=%s", id1, id3)
	}

	if len(id1) != 16 {
		t.Errorf("expected project ID length to be 16, got %d", len(id1))
	}
}

func TestGenerateProjectIDPortableHome(t *testing.T) {
	homeA := t.TempDir()
	homeB := t.TempDir()
	repoA := filepath.Join(homeA, ".work", "svtech", "sv-memory")
	repoB := filepath.Join(homeB, ".work", "svtech", "sv-memory")
	if err := os.MkdirAll(repoA, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(repoB, 0755); err != nil {
		t.Fatal(err)
	}

	t.Setenv("HOME", homeA)
	t.Setenv("USERPROFILE", homeA)
	idA := GenerateProjectID(repoA)
	if got := PortableProjectPath(repoA); got != "~/.work/svtech/sv-memory" {
		t.Fatalf("expected portable path ~/.work/svtech/sv-memory, got %q", got)
	}

	t.Setenv("HOME", homeB)
	t.Setenv("USERPROFILE", homeB)
	idB := GenerateProjectID(repoB)

	if idA != idB {
		t.Fatalf("expected identical portable ProjectID across homes: %s != %s", idA, idB)
	}
	if LegacyProjectID(repoA) == LegacyProjectID(repoB) {
		t.Fatal("expected distinct legacy ProjectIDs for different absolute home paths")
	}

	outside := "/opt/shared/repo"
	if GenerateProjectID(outside) != LegacyProjectID(outside) {
		t.Errorf("expected outside-$HOME path to match LegacyProjectID: %s != %s", GenerateProjectID(outside), LegacyProjectID(outside))
	}
}

func TestGetGitRootFallback(t *testing.T) {
	// Test GetGitRoot when not in a Git repository or using a temporary directory
	tempDir, err := os.MkdirTemp("", "sv-mem-config-test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	resolved, err := GetGitRoot(tempDir)
	if err != nil {
		t.Fatalf("expected no error from fallback, got: %v", err)
	}

	absTemp, err := filepath.Abs(tempDir)
	if err != nil {
		t.Fatalf("failed to resolve absolute path of temp dir: %v", err)
	}

	if resolved != absTemp {
		t.Errorf("expected resolved path to match absolute temp dir path: expected %s, got %s", absTemp, resolved)
	}
}

func TestLoadConfig(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "sv-mem-load-test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	cfg, err := LoadConfig(tempDir)
	if err != nil {
		t.Fatalf("expected LoadConfig to succeed: %v", err)
	}

	if cfg.ProjPath == "" {
		t.Error("expected ProjPath to be populated")
	}
	if cfg.ProjectID == "" {
		t.Error("expected ProjectID to be populated")
	}
	if cfg.ProjName == "" {
		t.Error("expected ProjName to be populated")
	}
	if cfg.DBPath == "" {
		t.Error("expected DBPath to be populated")
	}
}

func TestViperConfig(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "sv-mem-viper-test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Clean up config file created during test
	defer func() {
		os.RemoveAll(filepath.Join(tempDir, ".sv-memory"))
	}()

	customDBPath := filepath.Join(tempDir, "custom_storage.db")

	// Write config key to local path
	err = WriteConfigKey(tempDir, "default_db_path", customDBPath, true)
	if err != nil {
		t.Fatalf("failed to write config key: %v", err)
	}

	// Load configuration
	cfg, err := LoadConfig(tempDir)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	if cfg.DBPath != customDBPath {
		t.Errorf("expected DBPath to be %s, got %s", customDBPath, cfg.DBPath)
	}
}

func TestDefaultSettingsMatchesConstants(t *testing.T) {
	s := DefaultSettings()
	if s.MaxResponseTokens != DefaultMaxResponseTokens ||
		s.MaxFieldChars != DefaultMaxFieldChars ||
		s.SearchExpandChars != DefaultSearchExpandChars ||
		s.TimelineWhyChars != DefaultTimelineWhyChars ||
		s.BundleWhyChars != DefaultBundleWhyChars ||
		s.ContextPackMaxMemories != DefaultContextPackMaxMemories ||
		s.CompactionIntervalMin != DefaultCompactionIntervalMin ||
		s.GraphWatchDebounceMs != DefaultGraphWatchDebounceMs ||
		s.StaleSessionHours != DefaultStaleSessionHours ||
		s.DefaultReviewLimit != DefaultReviewLimit {
		t.Fatalf("DefaultSettings ints diverge from constants: %+v", s)
	}
	if s.ConflictThreshold != DefaultConflictThreshold {
		t.Errorf("ConflictThreshold = %v, want %v", s.ConflictThreshold, DefaultConflictThreshold)
	}
	if !s.AutoCompactionEnabled || !s.GraphWatcherEnabled || !s.GraphBoost {
		t.Errorf("expected boolean defaults to be true: %+v", s)
	}
	if s.GitSyncEnabled {
		t.Error("GitSyncEnabled should default false")
	}
	if s.PruneStaleDays != 0 {
		t.Errorf("PruneStaleDays = %d, want 0 (downstream default)", s.PruneStaleDays)
	}
}

func TestSettingsLoadsOverridesFromLocalConfig(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "sv-mem-settings-test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	overrides := map[string]interface{}{
		"conflict_threshold": 0.6,
		"max_field_chars":    500,
		"git_sync_enabled":   true,
	}
	for key, val := range overrides {
		if werr := WriteConfigKey(tempDir, key, val, true); werr != nil {
			t.Fatalf("failed to write %s: %v", key, werr)
		}
	}

	cfg, err := LoadConfig(tempDir)
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}
	if cfg.Settings.ConflictThreshold != 0.6 {
		t.Errorf("ConflictThreshold = %v, want 0.6", cfg.Settings.ConflictThreshold)
	}
	if cfg.Settings.MaxFieldChars != 500 {
		t.Errorf("MaxFieldChars = %d, want 500", cfg.Settings.MaxFieldChars)
	}
	if !cfg.Settings.GitSyncEnabled {
		t.Error("GitSyncEnabled should be true after override")
	}
}

func TestGitMetadata(t *testing.T) {
	tempDir := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q"},
		{"config", "user.name", "Test User"},
		{"config", "user.email", "test@example.com"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = tempDir
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %v (%s)", args, err, output)
		}
	}
	if err := os.WriteFile(filepath.Join(tempDir, "README.md"), []byte("test"), 0644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"add", "README.md"}, {"commit", "-q", "-m", "test"}} {
		cmd := exec.Command("git", args...)
		cmd.Dir = tempDir
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %v (%s)", args, err, output)
		}
	}

	if branch := GetGitBranch(tempDir); branch == "" {
		t.Error("GetGitBranch() returned an empty branch")
	}
	if commit := GetGitCommit(tempDir); commit == "" {
		t.Error("GetGitCommit() returned an empty commit")
	}
	if author := GetGitAuthor(tempDir); author != "Test User" {
		t.Errorf("GetGitAuthor() = %q, want Test User", author)
	}
}

func TestWriteConfigKeyRequiresProjectForLocalConfig(t *testing.T) {
	if err := WriteConfigKey("", "key", "value", true); err == nil {
		t.Error("WriteConfigKey() expected an error for empty local project path")
	}
}

func TestGlobalConfigUnifiedAndNoStrayHomeDir(t *testing.T) {
	fakeHome := t.TempDir()
	t.Setenv("HOME", fakeHome)
	t.Setenv("USERPROFILE", fakeHome)
	projDir := t.TempDir()

	// 1. Reading config must NOT create ~/.sv-memory or ~/.config/sv-memory.
	LoadGlobalAndLocalConfig(projDir)
	if _, err := os.Stat(filepath.Join(fakeHome, ".sv-memory")); !os.IsNotExist(err) {
		t.Fatalf("LoadGlobalAndLocalConfig created stray ~/.sv-memory")
	}
	if _, err := os.Stat(filepath.Join(fakeHome, ".config", "sv-memory")); !os.IsNotExist(err) {
		t.Fatalf("LoadGlobalAndLocalConfig created ~/.config/sv-memory on read")
	}

	// 2. Writing global config writes ~/.config/sv-memory/config.yaml, never ~/.sv-memory.
	if err := WriteConfigKey("", "tool_profile", "standard", false); err != nil {
		t.Fatalf("WriteConfigKey global failed: %v", err)
	}
	unifiedPath := filepath.Join(fakeHome, ".config", "sv-memory", "config.yaml")
	if _, err := os.Stat(unifiedPath); err != nil {
		t.Fatalf("expected unified global config at %s: %v", unifiedPath, err)
	}
	if _, err := os.Stat(filepath.Join(fakeHome, ".sv-memory")); !os.IsNotExist(err) {
		t.Fatalf("WriteConfigKey global created stray ~/.sv-memory")
	}

	// 3. Unified config wins over legacy ~/.sv-memory/config.yaml when both exist.
	legacyDir := filepath.Join(fakeHome, ".sv-memory")
	if err := os.MkdirAll(legacyDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacyDir, "config.yaml"), []byte("tool_profile: full\n"), 0644); err != nil {
		t.Fatal(err)
	}
	LoadGlobalAndLocalConfig(projDir)
	if got, _ := Get("tool_profile"); got != "standard" {
		t.Errorf("expected unified config to win (standard), got %v", got)
	}

	// 4. Legacy ~/.sv-memory/config.yaml is read as fallback when unified config is absent.
	if err := os.Remove(unifiedPath); err != nil {
		t.Fatal(err)
	}
	LoadGlobalAndLocalConfig(projDir)
	if got, _ := Get("tool_profile"); got != "full" {
		t.Errorf("expected legacy fallback (full), got %v", got)
	}
}
