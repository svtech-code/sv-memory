package config

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config holds configuration parameters for sv-memory.
type Config struct {
	DBPath          string
	ProjectID       string
	LegacyProjectID string
	ProjName        string
	ProjPath        string

	// Initialized reports whether ProjPath is an initialized sv-memory project
	// (contains .sv-memory/ and is not a denylisted location such as $HOME or
	// a temp root). See IsProjectInitialized.
	Initialized bool

	// Settings is the typed snapshot of the tunable configuration, loaded once
	// per process by LoadConfig. Consumers read the fields directly (fallbacks
	// are already applied), so no package outside this one imports viper.
	Settings Settings
}

// Compiled-in defaults for the tunable settings. They mirror the viper
// SetDefault values (see LoadGlobalAndLocalConfig) and the historical
// per-consumer fallbacks, and are the single source of truth for
// DefaultSettings.
const (
	DefaultMaxResponseTokens      = 4000
	DefaultMaxFieldChars          = 1000
	DefaultSearchExpandChars      = 300
	DefaultTimelineWhyChars       = 200
	DefaultBundleWhyChars         = 300
	DefaultBundleWhatChars        = 180
	DefaultBundleRecentDays       = 30
	DefaultContextPackMaxMemories = 5
	DefaultConflictThreshold      = 0.45
	DefaultCompactionIntervalMin  = 60
	DefaultGraphWatchDebounceMs   = 2000
	DefaultStaleSessionHours      = 24
	DefaultReviewLimit            = 10
	DefaultAutoBootMode           = AutoBootModeConventions
	DefaultToolProfile            = ToolProfileCore
)

// Tool profiles control which MCP tools are advertised by the server.
// "core" (default) exposes only the 15 essential workflow tools for maximum
// token economy and weak-model accuracy; "standard" adds extended tools;
// "full" exposes every tool including admin/maintenance tools.
const (
	ToolProfileCore     = "core"
	ToolProfileStandard = "standard"
	ToolProfileFull     = "full"
)

// NormalizeToolProfile returns a valid tool profile, defaulting to "core" for
// empty or unrecognized values.
func NormalizeToolProfile(profile string) string {
	switch strings.ToLower(strings.TrimSpace(profile)) {
	case ToolProfileStandard:
		return ToolProfileStandard
	case ToolProfileFull:
		return ToolProfileFull
	default:
		return ToolProfileCore
	}
}

// Auto-boot modes for the lazy session bootstrap. "conventions" (default)
// injects a compact, high-value digest of pinned memories + standards so agents
// on hook-less clients apply project conventions without the full bundle;
// "banner" injects only the one-line notice (maximum token economy); "full"
// injects the complete Auto-Boot Context Bundle.
const (
	AutoBootModeConventions = "conventions"
	AutoBootModeBanner      = "banner"
	AutoBootModeFull        = "full"
)

// NormalizeAutoBootMode returns a valid auto-boot mode, defaulting to
// "conventions" for empty or unrecognized values.
func NormalizeAutoBootMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case AutoBootModeBanner:
		return AutoBootModeBanner
	case AutoBootModeFull:
		return AutoBootModeFull
	default:
		return AutoBootModeConventions
	}
}

// Settings is a typed snapshot of the tunable configuration. Every field holds
// an effective value (default already applied), so consumers never re-implement
// fallback logic. PruneStaleDays is the one exception: 0 means "use the
// downstream PruneStaleMemories default", matching the historical behavior.
type Settings struct {
	MaxResponseTokens      int
	MaxFieldChars          int
	SearchExpandChars      int
	TimelineWhyChars       int
	BundleWhyChars         int
	BundleWhatChars        int
	BundleRecentDays       int
	ContextPackMaxMemories int
	ConflictThreshold      float64
	GitSyncEnabled         bool
	AutoCompactionEnabled  bool
	CompactionIntervalMin  int
	GraphWatcherEnabled    bool
	GraphWatchDebounceMs   int
	StaleSessionHours      int
	DefaultReviewLimit     int
	PruneStaleDays         int
	GraphBoost             bool
	AutoBootMode           string
	ToolProfile            string
	// RequireInit gates sv-memory to initialized projects only (default true).
	// Overridable with the SV_MEMORY_REQUIRE_INIT environment variable.
	RequireInit bool
}

// Active reports whether sv-memory should operate (persist sessions,
// memories and graph data) for this configuration: the project is
// initialized, or the require_init gate has been explicitly disabled.
func (c *Config) Active() bool {
	if c == nil || IsDisabledByEnv() {
		return false
	}
	return c.Initialized || !c.Settings.RequireInit
}

// DefaultSettings returns the compiled-in defaults. It is the base for
// loadSettings and the value carried by a Config built without LoadConfig
// (e.g. unit tests that construct Config directly).
func DefaultSettings() Settings {
	return Settings{
		MaxResponseTokens:      DefaultMaxResponseTokens,
		MaxFieldChars:          DefaultMaxFieldChars,
		SearchExpandChars:      DefaultSearchExpandChars,
		TimelineWhyChars:       DefaultTimelineWhyChars,
		BundleWhyChars:         DefaultBundleWhyChars,
		BundleWhatChars:        DefaultBundleWhatChars,
		BundleRecentDays:       DefaultBundleRecentDays,
		ContextPackMaxMemories: DefaultContextPackMaxMemories,
		ConflictThreshold:      DefaultConflictThreshold,
		GitSyncEnabled:         false,
		AutoCompactionEnabled:  true,
		CompactionIntervalMin:  DefaultCompactionIntervalMin,
		GraphWatcherEnabled:    true,
		GraphWatchDebounceMs:   DefaultGraphWatchDebounceMs,
		StaleSessionHours:      DefaultStaleSessionHours,
		DefaultReviewLimit:     DefaultReviewLimit,
		PruneStaleDays:         0,
		GraphBoost:             true,
		AutoBootMode:           DefaultAutoBootMode,
		ToolProfile:            DefaultToolProfile,
		RequireInit:            true,
	}
}

// loadSettings overlays the merged viper values onto the compiled defaults,
// preserving the historical fallback rules: non-positive integers/floats keep
// the default, booleans are taken as-is, and prune_stale_days keeps 0 to signal
// "use the downstream default". max_response_tokens is read without a guard so
// an explicit 0 still means "unlimited".
func loadSettings() Settings {
	s := DefaultSettings()
	// max_response_tokens is read without a positive guard: the key has a
	// viper default (4000), and an explicitly configured 0 means "unlimited",
	// matching the historical resolveTokenBudget behavior.
	s.MaxResponseTokens = viper.GetInt("max_response_tokens")
	if v := viper.GetInt("max_field_chars"); v > 0 {
		s.MaxFieldChars = v
	}
	if v := viper.GetInt("search_expand_chars"); v > 0 {
		s.SearchExpandChars = v
	}
	if v := viper.GetInt("timeline_why_chars"); v > 0 {
		s.TimelineWhyChars = v
	}
	if v := viper.GetInt("bundle_why_chars"); v > 0 {
		s.BundleWhyChars = v
	}
	if v := viper.GetInt("bundle_what_chars"); v > 0 {
		s.BundleWhatChars = v
	}
	if viper.IsSet("bundle_recent_days") {
		if v := viper.GetInt("bundle_recent_days"); v >= 0 {
			s.BundleRecentDays = v
		}
	}
	if v := viper.GetInt("context_pack_max_memories"); v > 0 {
		s.ContextPackMaxMemories = v
	}
	if v := viper.GetFloat64("conflict_threshold"); v > 0 {
		s.ConflictThreshold = v
	}
	if v := viper.GetInt("compaction_interval_minutes"); v > 0 {
		s.CompactionIntervalMin = v
	}
	if v := viper.GetInt("graph_watch_debounce_ms"); v > 0 {
		s.GraphWatchDebounceMs = v
	}
	if v := viper.GetInt("stale_session_hours"); v > 0 {
		s.StaleSessionHours = v
	}
	if v := viper.GetInt("default_review_limit"); v > 0 {
		s.DefaultReviewLimit = v
	}
	s.GitSyncEnabled = viper.GetBool("git_sync_enabled")
	s.AutoCompactionEnabled = viper.GetBool("auto_compaction_enabled")
	s.GraphWatcherEnabled = viper.GetBool("graph_watcher_enabled")
	s.GraphBoost = viper.GetBool("graph_boost")
	s.PruneStaleDays = viper.GetInt("prune_stale_days")
	s.AutoBootMode = NormalizeAutoBootMode(viper.GetString("autoboot_mode"))
	s.ToolProfile = NormalizeToolProfile(viper.GetString("tool_profile"))
	s.RequireInit = viper.GetBool("require_init")
	if v, ok := requireInitFromEnv(); ok {
		s.RequireInit = v
	}
	return s
}

// GlobalConfigDir returns the unified global configuration directory
// (~/.config/sv-memory) without creating it.
func GlobalConfigDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("could not resolve home directory: %w", err)
	}
	return filepath.Join(home, ".config", "sv-memory"), nil
}

// GlobalConfigPath returns the unified global config.yaml path
// (~/.config/sv-memory/config.yaml) without creating directories.
func GlobalConfigPath() (string, error) {
	dir, err := GlobalConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.yaml"), nil
}

// LoadGlobalAndLocalConfig loads default, global (~/.config/sv-memory/config.yaml,
// with read-only fallback to legacy ~/.sv-memory/config.yaml), and local
// (.sv-memory/config.yaml) configuration settings without creating directories.
func LoadGlobalAndLocalConfig(projPath string) {
	viper.SetConfigType("yaml")

	// Set default configuration values
	viper.SetDefault("default_db_path", "")
	// Git sync is opt-in: memories stay local unless a project explicitly
	// enables sharing. This prevents publishing internal memory in public repos.
	viper.SetDefault("git_sync_enabled", false)
	viper.SetDefault("conflict_threshold", 0.45)
	viper.SetDefault("default_review_limit", 10)
	viper.SetDefault("auto_compaction_enabled", true)
	viper.SetDefault("compaction_interval_minutes", 60)
	viper.SetDefault("max_response_tokens", 4000)
	viper.SetDefault("max_field_chars", 1000)
	viper.SetDefault("search_expand_chars", 300)
	viper.SetDefault("timeline_why_chars", 200)
	viper.SetDefault("bundle_why_chars", 300)
	viper.SetDefault("bundle_what_chars", DefaultBundleWhatChars)
	viper.SetDefault("bundle_recent_days", DefaultBundleRecentDays)
	viper.SetDefault("context_pack_max_memories", 5)
	viper.SetDefault("graph_boost", true)
	viper.SetDefault("graph_watcher_enabled", true)
	viper.SetDefault("graph_watch_debounce_ms", 2000)
	viper.SetDefault("stale_session_hours", 24)
	viper.SetDefault("tool_profile", DefaultToolProfile)
	viper.SetDefault("autoboot_mode", DefaultAutoBootMode)
	viper.SetDefault("require_init", true)

	// Routing recipe defaults (all enabled).
	viper.SetDefault("routing.recipes.nextjs.enabled", true)
	viper.SetDefault("routing.recipes.nuxt.enabled", true)
	viper.SetDefault("routing.recipes.sveltekit.enabled", true)
	viper.SetDefault("routing.recipes.laravel.enabled", true)
	viper.SetDefault("routing.recipes.react-router.enabled", true)

	// 1. Load global config: ~/.config/sv-memory/config.yaml (read-only fallback: ~/.sv-memory/config.yaml)
	if globalPath, err := GlobalConfigPath(); err == nil {
		if _, errExists := os.Stat(globalPath); errExists == nil {
			viper.SetConfigFile(globalPath)
			_ = viper.ReadInConfig()
		} else if home, herr := os.UserHomeDir(); herr == nil {
			legacyPath := filepath.Join(home, ".sv-memory", "config.yaml")
			if _, errLegacy := os.Stat(legacyPath); errLegacy == nil {
				viper.SetConfigFile(legacyPath)
				_ = viper.ReadInConfig()
			}
		}
	}

	// 2. Merge local config if exists: <projPath>/.sv-memory/config.yaml
	if projPath != "" {
		localPath := filepath.Join(projPath, ".sv-memory", "config.yaml")
		if _, errExists := os.Stat(localPath); errExists == nil {
			localViper := viper.New()
			localViper.SetConfigFile(localPath)
			localViper.SetConfigType("yaml")
			if errRead := localViper.ReadInConfig(); errRead == nil {
				for _, key := range localViper.AllKeys() {
					viper.Set(key, localViper.Get(key))
				}
			}
		}
	}
}

// WriteConfigKey sets and saves a configuration parameter in either the global
// config file or the project-local config file.
func WriteConfigKey(projPath string, key string, val interface{}, local bool) error {
	var configPath string
	if local {
		if projPath == "" {
			return fmt.Errorf("local configuration requires an active project path")
		}
		localDir := filepath.Join(projPath, ".sv-memory")
		_ = os.MkdirAll(localDir, 0755)
		configPath = filepath.Join(localDir, "config.yaml")
	} else {
		globalDir, err := GlobalConfigDir()
		if err != nil {
			return err
		}
		if mkErr := os.MkdirAll(globalDir, 0755); mkErr != nil {
			return fmt.Errorf("could not create global config directory: %w", mkErr)
		}
		configPath = filepath.Join(globalDir, "config.yaml")
	}

	// Read existing keys to avoid overwriting unrelated settings
	v := viper.New()
	v.SetConfigFile(configPath)
	v.SetConfigType("yaml")
	if _, err := os.Stat(configPath); err == nil {
		_ = v.ReadInConfig()
	}

	v.Set(key, val)

	// WriteConfig might fail if the file is new, fallback to WriteConfigAs
	if err := v.WriteConfig(); err != nil {
		if errWrite := v.WriteConfigAs(configPath); errWrite != nil {
			return fmt.Errorf("failed to save config to %s: %w", configPath, errWrite)
		}
	}

	return nil
}

// GetDBPath returns the default global SQLite database path.
func GetDBPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("could not get user home directory: %w", err)
	}
	dbDir := filepath.Join(home, ".config", "sv-memory")
	if err := os.MkdirAll(dbDir, 0755); err != nil {
		return "", fmt.Errorf("could not create configuration directory: %w", err)
	}
	return filepath.Join(dbDir, "storage.db"), nil
}

// RoutingEnabled reports whether a built-in routing recipe is enabled in config.
// Recipes are keyed by framework name: "nextjs", "nuxt", "sveltekit".
// Returns true by default (all recipes enabled) unless explicitly disabled.
func RoutingEnabled(recipe string) bool {
	key := fmt.Sprintf("routing.recipes.%s.enabled", recipe)
	if !viper.IsSet(key) {
		return true
	}
	return viper.GetBool(key)
}

// Get returns the effective value of a configuration key from the merged
// global+local store, and whether the key is set. It lets the CLI config
// commands inspect values without importing viper directly.
func Get(key string) (interface{}, bool) {
	if !viper.IsSet(key) {
		return nil, false
	}
	return viper.Get(key), true
}

// BundleWhyChars returns the configured Auto-Boot rationale truncation cap,
// falling back to the compiled default when bundle_why_chars is unset or
// non-positive. Exposed so the memory package delegates the read here instead
// of importing viper itself.
func BundleWhyChars() int {
	if v := viper.GetInt("bundle_why_chars"); v > 0 {
		return v
	}
	return DefaultBundleWhyChars
}

// BundleWhatChars returns the configured Auto-Boot title truncation cap
// for non-standard sections, falling back to DefaultBundleWhatChars.
func BundleWhatChars() int {
	if v := viper.GetInt("bundle_what_chars"); v > 0 {
		return v
	}
	return DefaultBundleWhatChars
}

// BundleRecentDays returns the recency window in days for volatile
// Auto-Boot sections (Recent Work, Postmortems, Recent Q&A). A value of
// 0 disables age filtering.
func BundleRecentDays() int {
	if viper.IsSet("bundle_recent_days") {
		if v := viper.GetInt("bundle_recent_days"); v >= 0 {
			return v
		}
	}
	return DefaultBundleRecentDays
}

// gitCommandTimeout bounds how long any git helper may wait before giving up.
// Git runs on the hot path of every sv_mem_save; a hung git process (e.g. on a
// locked or networked repository) must not block the CLI indefinitely.
const gitCommandTimeout = 5 * time.Second

// runGit executes a git command in projPath with a timeout and returns its
// trimmed stdout. The timeout is applied via CommandContext so a stalled git
// process is cancelled instead of blocking forever.
func runGit(projPath string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), gitCommandTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = projPath
	out, err := cmd.Output()
	return strings.TrimSpace(string(out)), err
}

// GetGitRoot executes a git command to find the root of the repository.
func GetGitRoot(cwd string) (string, error) {
	out, err := runGit(cwd, "rev-parse", "--show-toplevel")
	if err != nil {
		// Fallback to current working directory if not a git repo
		abs, errAbs := filepath.Abs(cwd)
		if errAbs != nil {
			return cwd, fmt.Errorf("not a git repository and cannot resolve absolute path: %w", err)
		}
		return abs, nil
	}
	return out, nil
}

// LegacyProjectID computes the pre-v0.31 project ID by hashing the cleaned
// absolute path directly. Used to auto-migrate existing SQLite projects to the
// portable $HOME-normalized ProjectID.
func LegacyProjectID(projPath string) string {
	hash := sha256.Sum256([]byte(filepath.Clean(projPath)))
	return hex.EncodeToString(hash[:])[:16]
}

// PortableProjectPath normalizes projPath relative to the user's home
// directory ("~/<slash-rel>") when projPath resides inside $HOME, so the
// resulting ProjectID is identical across machines, usernames, and OSes that
// share the same relative directory layout under $HOME. Paths outside $HOME
// keep their cleaned slash-normalized form.
func PortableProjectPath(projPath string) string {
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		canonHome := canonicalPath(home)
		canonProj := canonicalPath(projPath)
		if canonHome != "" && canonProj != "" {
			if rel, rErr := filepath.Rel(canonHome, canonProj); rErr == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				return "~/" + filepath.ToSlash(rel)
			}
		}
	}
	return filepath.Clean(projPath)
}

// GenerateProjectID generates a stable hash for a given project path,
// normalizing $HOME prefixes to "~/" for cross-machine portability.
func GenerateProjectID(projPath string) string {
	hash := sha256.Sum256([]byte(PortableProjectPath(projPath)))
	return hex.EncodeToString(hash[:])[:16] // Keep it a clean 16-character hex string
}

// LoadConfig initializes the configuration for the current project.
func LoadConfig(cwd string) (*Config, error) {
	gitRoot, err := resolveProjectPath(cwd)
	if err != nil {
		return nil, err
	}

	// Load configuration file hierarchy using Viper
	LoadGlobalAndLocalConfig(gitRoot)

	dbPath := viper.GetString("default_db_path")
	if dbPath == "" {
		dbPath, err = GetDBPath()
		if err != nil {
			return nil, err
		}
	} else {
		// Expand home directory if it starts with ~
		if strings.HasPrefix(dbPath, "~") {
			home, errHome := os.UserHomeDir()
			if errHome == nil {
				dbPath = filepath.Join(home, dbPath[1:])
			}
		}
	}

	projName := filepath.Base(gitRoot)
	projID := GenerateProjectID(gitRoot)
	legacyID := LegacyProjectID(gitRoot)

	return &Config{
		DBPath:          dbPath,
		ProjectID:       projID,
		LegacyProjectID: legacyID,
		ProjName:        projName,
		ProjPath:        gitRoot,
		Initialized:     IsProjectInitialized(gitRoot),
		Settings:        loadSettings(),
	}, nil
}

// GetGitBranch returns the current git branch name.
func GetGitBranch(projPath string) string {
	out, err := runGit(projPath, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return ""
	}
	return out
}

// GetGitCommit returns the current short git commit hash.
func GetGitCommit(projPath string) string {
	out, err := runGit(projPath, "rev-parse", "--short", "HEAD")
	if err != nil {
		return ""
	}
	return out
}

// GetGitAuthor returns the git configuration user name.
func GetGitAuthor(projPath string) string {
	out, err := runGit(projPath, "config", "user.name")
	if err != nil || out == "" {
		// Fallback: derive the identity email from GIT_AUTHOR_IDENT
		// ("Name <email> timestamp tz") without a second subprocess look-up.
		if ident, identErr := runGit(projPath, "var", "GIT_AUTHOR_IDENT"); identErr == nil {
			if start, end := strings.Index(ident, "<"), strings.Index(ident, ">"); start >= 0 && end > start {
				return ident[start+1 : end]
			}
		}
		return ""
	}
	return out
}

// GetGitMetadata returns the project's current branch, short commit hash, and
// configured author in a single burst. Callers on the hot path (e.g. every
// sv_mem_save) should invoke this once and cache the result instead of calling
// GetGitBranch/GetGitCommit/GetGitAuthor separately, which would spawn up to
// four git subprocesses.
func GetGitMetadata(projPath string) (branch, commit, author string) {
	branch = GetGitBranch(projPath)
	commit = GetGitCommit(projPath)
	author = GetGitAuthor(projPath)
	return
}
