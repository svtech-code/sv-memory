package main

import (
	"database/sql"
	"fmt"
	"os"
	"runtime"

	"github.com/spf13/cobra"

	"github.com/svtech-code/sv-memory/internal/config"
	"github.com/svtech-code/sv-memory/internal/db"
	"github.com/svtech-code/sv-memory/internal/graph"
	"github.com/svtech-code/sv-memory/internal/memory"
)

// version and commit are injected at build time via -ldflags
// (e.g. -X main.version=v0.1.0 -X main.commit=<short-sha>). They default to
// "dev"/"unknown" for local builds.
var (
	version = "dev"
	commit  = "unknown"
)

// withDB opens the configured SQLite database without requiring the current
// working directory to be an initialized project (for global admin commands).
func withDB(fn func(cfg *config.Config, database *sql.DB) error) error {
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get current working directory: %w", err)
	}
	cfg, err := config.LoadConfig(cwd)
	if err != nil {
		return err
	}
	database, err := db.InitDB(cfg.DBPath)
	if err != nil {
		return err
	}
	defer database.Close()
	return fn(cfg, database)
}

func withProject(fn func(cfg *config.Config, database *sql.DB) error) error {
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get current working directory: %w", err)
	}
	cfg, err := config.LoadConfig(cwd)
	if err != nil {
		return err
	}
	if !cfg.Active() {
		return fmt.Errorf("sv-memory: directory %s is not initialized (run 'sv-memory init' first)", cfg.ProjPath)
	}
	database, err := db.InitDB(cfg.DBPath)
	if err != nil {
		return err
	}
	defer database.Close()
	if err := db.MigrateProjectID(database, cfg.LegacyProjectID, cfg.ProjectID, cfg.ProjName, cfg.ProjPath); err != nil {
		return err
	}
	return fn(cfg, database)
}

// withProjectSilent runs fn when the current directory is an active project,
// and exits silently (nil) without opening storage.db otherwise. Intended for
// hook-invoked and background capture commands (fail-open).
func withProjectSilent(fn func(cfg *config.Config, database *sql.DB) error) error {
	cwd, err := os.Getwd()
	if err != nil {
		return nil
	}
	cfg, err := config.LoadConfig(cwd)
	if err != nil || !cfg.Active() {
		return nil
	}
	database, err := db.InitDB(cfg.DBPath)
	if err != nil {
		return err
	}
	defer database.Close()
	_ = db.MigrateProjectID(database, cfg.LegacyProjectID, cfg.ProjectID, cfg.ProjName, cfg.ProjPath)
	return fn(cfg, database)
}

var rootCmd = &cobra.Command{
	Use:   "sv-memory",
	Short: "sv-memory: Context Memory and Structural Code Graph for AI Agents",
	Long:  `sv-memory is a CLI tool and Model Context Protocol (MCP) server that records architectural decisions, coding guidelines, and code graphs to prevent context amnesia in AI agents.`,
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Show the sv-memory version",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("sv-memory %s\n", version)
		if commit != "unknown" && commit != "" {
			fmt.Printf("commit: %s\n", commit)
		}
		fmt.Printf("go: %s %s/%s\n", runtime.Version(), runtime.GOOS, runtime.GOARCH)
	},
}

func init() {
	registerGraphCommands()
	registerCoreCommands()
	registerDeleteCommands()
	registerProjectCommands()
	registerSyncAndExportCommands()
	registerConflictCommands()
	registerHookCommands()
	registerPermissionCommands()
	registerConfigCommands()
}

func registerGraphCommands() {
	graphCmd.AddCommand(rebuildCmd)
	graphCmd.AddCommand(graphPathCmd)
	graphCmd.AddCommand(graphExplainCmd)
	graphCmd.AddCommand(graphCommunitiesCmd)
	graphWikiCmd.Flags().StringP("output", "o", "graph-wiki", "Output directory for wiki pages")
	graphCmd.AddCommand(graphWikiCmd)
	graphCmd.AddCommand(graphMergeCmd)
	graphMergeCmd.Flags().StringP("output", "o", "", "Output JSON file path")
	graphReportCmd.Flags().StringP("output", "o", "GRAPH_REPORT.md", "Output markdown file path")
	graphReportCmd.Flags().Int("god-nodes", 10, "Number of top god nodes to include")
	graphReportCmd.Flags().Int("communities", 10, "Number of top communities to include")
	graphReportCmd.Flags().Int("connections", 10, "Number of surprising connections to include")
	graphCmd.AddCommand(graphReportCmd)
	graphCmd.AddCommand(graphVizCmd)
	graphVizCmd.Flags().StringP("output", "o", "graph.html", "Output HTML file path")
	graphVizCmd.Flags().Bool("open", true, "Open the visualization in the default browser automatically")
	graphDiffCmd.Flags().Bool("blast-radius", true, "Include blast radius risk analysis for changed files")
	graphPathCmd.Flags().IntVar(&graphPathMaxHops, "max-hops", graph.DefaultMaxHops, "Maximum number of hops for the shortest-path search")
	graphCmd.AddCommand(graphDiffCmd)
}

func registerCoreCommands() {
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(updateCmd)
	rootCmd.AddCommand(mcpCmd)
	rootCmd.AddCommand(tuiCmd)
	rootCmd.AddCommand(diagnoseCmd)
	rootCmd.AddCommand(statsCmd)
	rootCmd.AddCommand(compactCmd)
	rootCmd.AddCommand(exportCmd)
	rootCmd.AddCommand(importCmd)
	rootCmd.AddCommand(deleteCmd)
	rootCmd.AddCommand(projectsCmd)
	rootCmd.AddCommand(graphCmd)
	rootCmd.AddCommand(contextCmd)
	rootCmd.AddCommand(captureCmd)
	rootCmd.AddCommand(sessionCmd)
	captureCmd.AddCommand(capturePromptCmd)
}

func registerDeleteCommands() {
	deleteCmd.AddCommand(deleteSessionCmd)
	deleteCmd.AddCommand(deleteProjectCmd)
	deleteProjectCmd.Flags().Bool("hard", false, "Permanently remove all associated data instead of soft-deleting")
}

func registerProjectCommands() {
	projectsCmd.AddCommand(projectsListCmd)
	projectsCmd.AddCommand(projectsPruneCmd)
	projectsCmd.AddCommand(projectsConsolidateCmd)
}

func registerSyncAndExportCommands() {
	rootCmd.AddCommand(syncCmd)
	rootCmd.AddCommand(configureCmd)
	rootCmd.AddCommand(obsidianExportCmd)
	obsidianExportCmd.Flags().StringP("output", "o", ".obsidian-sv-memory", "Output directory for the Obsidian vault")
}

func registerConflictCommands() {
	conflictsCmd.AddCommand(conflictsListCmd)
	conflictsCmd.AddCommand(conflictsStatsCmd)
	conflictsCmd.AddCommand(conflictsScanCmd)
	conflictsCmd.AddCommand(conflictsIgnoreCmd)
	rootCmd.AddCommand(conflictsCmd)

	conflictsListCmd.Flags().String("status", "", "Filter by status: pending, judged, or ignored")
	conflictsListCmd.Flags().String("project", "", "Filter by project ID")
	conflictsScanCmd.Flags().Bool("apply", false, "Save scanned potential conflicts to database")
	conflictsScanCmd.Flags().Bool("dry-run", false, "Do not save scanned potential conflicts to database (default)")
	conflictsScanCmd.Flags().Int("max-insert", memory.DefaultScanLimit, "Maximum number of conflicts to save")
	conflictsScanCmd.Flags().Float64("threshold", config.DefaultConflictThreshold, "Jaccard similarity threshold for descriptions")
}

func registerHookCommands() {
	hooksInstallCmd.Flags().Bool("strict", false, "accepted for backward compatibility (strict is now the default)")
	hooksInstallCmd.Flags().Bool("soft", false, "Install soft hooks (nudge-only, no graph-first redirect)")
	hooksInstallCmd.Flags().Bool("context-injection", false, "Enable silent context injection (Claude Code first-read context packs)")
	hooksInstallCmd.Flags().String("platform", "", "Target platform (claude-code, codex, antigravity, opencode, git). Default: all")
	hooksUninstallCmd.Flags().Bool("context-injection", false, "Also disable silent context injection (remove the marker)")
	hooksUninstallCmd.Flags().String("platform", "", "Target platform (claude-code, codex, antigravity, opencode, git). Default: all")

	hooksAgyPreToolCmd.Flags().Bool("strict", false, "Enable strict graph-first redirect on first source read")

	hooksCmd.AddCommand(hooksInstallCmd)
	hooksCmd.AddCommand(hooksUninstallCmd)
	hooksCmd.AddCommand(hooksStatusCmd)
	hooksCmd.AddCommand(hooksAgyPreInvocationCmd)
	hooksCmd.AddCommand(hooksAgyPreToolCmd)
	hooksCmd.AddCommand(hooksClaudeSessionStartCmd)
	rootCmd.AddCommand(hooksCmd)
}

func registerPermissionCommands() {
	permissionsCmd.AddCommand(permissionsListCmd)
	permissionsCmd.AddCommand(permissionsStatusCmd)
	permissionsCmd.AddCommand(permissionsGrantCmd)
	permissionsCmd.AddCommand(permissionsRevokeCmd)
	rootCmd.AddCommand(permissionsCmd)
	permissionsGrantCmd.Flags().String("platform", "", "Target platform (antigravity, claude-code, opencode, codex)")
	permissionsGrantCmd.Flags().Bool("all", false, "Grant all sv-memory tools")
	permissionsGrantCmd.Flags().StringSlice("tool", nil, "Comma-separated tool names to grant (see 'permissions list')")
	permissionsGrantCmd.Flags().Bool("dry-run", false, "Show what would be granted without writing")
	permissionsRevokeCmd.Flags().String("platform", "", "Target platform (antigravity, claude-code, opencode, codex)")
	permissionsRevokeCmd.Flags().Bool("dry-run", false, "Show what would be revoked without writing")
	permissionsStatusCmd.Flags().String("platform", "", "Show status for a single platform (default: all)")
}

func registerConfigCommands() {
	configureCmd.AddCommand(configGetCmd)
	configureCmd.AddCommand(configSetCmd)
	configureCmd.AddCommand(configListCmd)
	configSetCmd.Flags().Bool("local", false, "Write to project-local configuration (.sv-memory/config.yaml)")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
