package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/svtech-code/sv-memory/internal/config"
	"github.com/svtech-code/sv-memory/internal/db"
	"github.com/svtech-code/sv-memory/internal/hook"
	"github.com/svtech-code/sv-memory/internal/memory"
	"github.com/svtech-code/sv-memory/internal/protocol"
)

// setupAgents lists every agent supported by `sv-memory init` project wiring.
var setupAgents = []string{"claude-code", "opencode", "cursor", "antigravity", "codex", "pi"}

// installedAgents detects which supported agents are already configured in cwd.
func installedAgents(cwd string) []string {
	installed := make([]string, 0)
	if statusClaudeCode(cwd) {
		installed = append(installed, "claude-code")
	}
	if statusAntigravity(cwd) {
		installed = append(installed, "antigravity")
	}
	if statusCursor(cwd) {
		installed = append(installed, "cursor")
	}
	if statusOpenCode(cwd) {
		installed = append(installed, "opencode")
	}
	if statusCodex(cwd) {
		installed = append(installed, "codex")
	}
	if statusPi(cwd) {
		installed = append(installed, "pi")
	}
	return installed
}

// setupAgentWiringMode wires a single agent end-to-end inside the project
// (Option A: project-local files only; global MCP/permissions belong to configure).
func setupAgentWiringMode(agent string, mode hook.Mode) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}

	execPath, err := os.Executable()
	if err != nil {
		return err
	}
	execPath = filepath.Clean(execPath)

	switch agent {
	case "claude-code":
		return setupClaudeCode(cwd, execPath, mode)
	case "opencode":
		return setupOpenCode(cwd, mode)
	case "cursor":
		return setupCursor(cwd, execPath)
	case "antigravity":
		return setupAntigravity(cwd, mode)
	case "codex":
		return setupCodex(cwd, execPath)
	case "pi":
		return setupPi(cwd, execPath)
	default:
		return fmt.Errorf("unsupported agent %q (supported: %v)", agent, setupAgents)
	}
}

// configureTargetAgentsMode wires the specified agents with explicit mode.
func configureTargetAgentsMode(cwd string, mode hook.Mode, agents []string) error {
	anyErr := false
	for _, a := range agents {
		found := false
		for _, sa := range setupAgents {
			if a == sa {
				found = true
				break
			}
		}
		if !found {
			fmt.Printf("⚠️  Warning: unsupported agent %q (supported: %v)\n", a, setupAgents)
			anyErr = true
			continue
		}

		if err := setupAgentWiringMode(a, mode); err != nil {
			fmt.Printf("⚠️  Warning: agent setup for %s encountered an issue: %v\n", a, err)
			anyErr = true
		}
	}
	if anyErr {
		return fmt.Errorf("one or more agent setups failed during initialization")
	}
	return nil
}

func setupClaudeCode(cwd, execPath string, mode hook.Mode) error {
	// MCP config: if claude CLI is absent, write project-local .mcp.json.
	// Otherwise global MCP registration/permissions belong to `sv-memory configure`.
	if !commandAvailable("claude") {
		if err := writeProjectMCPJSON(cwd, execPath); err != nil {
			return err
		}
		fmt.Println("✅ claude-code: wrote project .mcp.json (claude CLI not found on PATH).")
	} else if ok, _ := config.IsGlobalMCPConfigured("claude-code"); !ok {
		fmt.Println("⚠️  claude-code: global MCP not configured yet. Run 'sv-memory configure' once.")
	}

	// Hooks: PreToolUse + lifecycle (SessionStart, SessionEnd, PreCompact,
	// SubagentStop) written to .claude/hooks/ and registered in settings.json.
	eng := hook.New(cwd, mode)
	results := eng.Install([]hook.Platform{hook.PlatformClaudeCode})
	if err := reportHookResults("claude-code", results); err != nil {
		return err
	}

	if err := injectProtocol(cwd); err != nil {
		return err
	}

	fmt.Println("✅ claude-code project setup complete. Restart Claude Code to activate.")
	return nil
}

func setupOpenCode(cwd string, mode hook.Mode) error {
	if ok, _ := config.IsGlobalMCPConfigured("opencode"); !ok {
		fmt.Println("⚠️  opencode: global MCP not configured yet. Run 'sv-memory configure' once.")
	}

	// Skill + protocol injection + conventions projection (project-local only).
	eng := hook.New(cwd, mode)
	results := eng.Install([]hook.Platform{hook.PlatformOpenCode})
	if err := reportHookResults("opencode", results); err != nil {
		return err
	}
	if cfg, cfgErr := config.LoadConfig(cwd); cfgErr == nil {
		if database, dbErr := db.InitDB(cfg.DBPath); dbErr == nil {
			_ = memory.SyncConventionsProjection(database, cfg.ProjectID, cwd)
			_ = database.Close()
		}
	}

	fmt.Println("✅ opencode project setup complete. Restart OpenCode to activate.")
	return nil
}

func setupCursor(cwd, execPath string) error {
	path, err := config.ConfigureCursor(cwd, execPath)
	if err != nil {
		return fmt.Errorf("cursor MCP config failed: %w", err)
	}
	fmt.Printf("✅ cursor: wrote %s\n", path)
	if err := injectProtocol(cwd); err != nil {
		return err
	}
	fmt.Println("✅ cursor setup complete. Restart Cursor to activate.")
	return nil
}

func setupPi(cwd string, execPath string) error {
	path, err := config.ConfigurePi(cwd, execPath)
	if err != nil {
		return fmt.Errorf("pi MCP config failed: %w", err)
	}
	fmt.Printf("✅ pi: wrote %s\n", path)
	if err := injectProtocol(cwd); err != nil {
		return err
	}
	fmt.Println("✅ pi setup complete. Pi reads .pi/mcp.json and AGENTS.md automatically.")
	return nil
}

func setupAntigravity(cwd string, mode hook.Mode) error {
	if ok, _ := config.IsGlobalMCPConfigured("antigravity"); !ok {
		fmt.Println("⚠️  antigravity: global MCP not configured yet. Run 'sv-memory configure' once.")
	}

	eng := hook.New(cwd, mode)
	results := eng.Install([]hook.Platform{hook.PlatformAntigravity})
	if err := reportHookResults("antigravity", results); err != nil {
		return err
	}

	if err := injectProtocol(cwd); err != nil {
		return err
	}

	fmt.Println("✅ antigravity project setup complete. Restart Antigravity CLI to activate.")
	return nil
}

func setupCodex(cwd string, execPath string) error {
	path, err := config.ConfigureCodex(cwd, execPath)
	if err != nil {
		return fmt.Errorf("codex MCP config failed: %w", err)
	}
	fmt.Printf("✅ codex: wrote %s\n", path)

	if err := injectProtocol(cwd); err != nil {
		return err
	}

	fmt.Println("✅ codex setup complete. Codex reads the MCP instructions and AGENTS.md automatically.")
	return nil
}

// setupStatus prints the installation status for every supported agent and git.
func setupStatus() error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}

	fmt.Println("=== sv-memory Setup Status ===")
	fmt.Println()

	statuses := []struct {
		name      string
		installed bool
	}{
		{"claude-code", statusClaudeCode(cwd)},
		{"antigravity", statusAntigravity(cwd)},
		{"cursor", statusCursor(cwd)},
		{"opencode", statusOpenCode(cwd)},
		{"codex", statusCodex(cwd)},
		{"pi", statusPi(cwd)},
		{"git", statusGit(cwd)},
	}
	for _, s := range statuses {
		if s.installed {
			fmt.Printf("  ✅ %-14s installed\n", s.name)
		} else {
			fmt.Printf("  ❌ %-14s not installed\n", s.name)
		}
	}
	return nil
}

func statusClaudeCode(cwd string) bool {
	return hook.New(cwd, hook.ModeSoft).Status([]hook.Platform{hook.PlatformClaudeCode})[hook.PlatformClaudeCode]
}

func statusOpenCode(cwd string) bool {
	return hook.New(cwd, hook.ModeSoft).Status([]hook.Platform{hook.PlatformOpenCode})[hook.PlatformOpenCode]
}

func statusCursor(cwd string) bool {
	return hook.New(cwd, hook.ModeSoft).Status([]hook.Platform{hook.PlatformCursor})[hook.PlatformCursor]
}

func statusAntigravity(cwd string) bool {
	return hook.New(cwd, hook.ModeSoft).Status([]hook.Platform{hook.PlatformAntigravity})[hook.PlatformAntigravity]
}

func statusCodex(cwd string) bool {
	return configFileContains(filepath.Join(cwd, ".codex", "config.toml"), "sv-memory")
}

func statusPi(cwd string) bool {
	return configFileContains(filepath.Join(cwd, ".pi", "mcp.json"), "sv-memory")
}

func statusGit(cwd string) bool {
	return hook.New(cwd, hook.ModeSoft).Status([]hook.Platform{hook.PlatformGit})[hook.PlatformGit]
}

// configFileContains reports whether the file at path exists and contains substr.
func configFileContains(path, substr string) bool {
	if path == "" {
		return false
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	return strings.Contains(string(b), substr)
}

func reportHookResults(agent string, results []hook.InstallResult) error {
	for _, r := range results {
		if r.Err != nil {
			return fmt.Errorf("%s hooks failed: %w", agent, r.Err)
		}
		for _, f := range r.Files {
			fmt.Printf("✅ %s: %s\n", agent, f)
		}
	}
	return nil
}

func injectProtocol(projPath string) error {
	injected, err := protocol.InjectProtocol(projPath)
	if err != nil {
		return fmt.Errorf("protocol injection failed: %w", err)
	}
	for _, f := range injected {
		fmt.Printf("✅ protocol rules injected into: %s\n", f)
	}
	return nil
}

// writeProjectMCPJSON writes a project-local .mcp.json (Claude Code reads it
// from the project root) merging any existing servers.
func writeProjectMCPJSON(projPath, execPath string) error {
	return config.WriteJSONMCPServersWithArgs(filepath.Join(projPath, ".mcp.json"), execPath, []string{"mcp", "--project", filepath.Clean(projPath)})
}

func commandAvailable(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}
