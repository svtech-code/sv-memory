package config

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// TargetTool represents an editor or CLI tool compatible with sv-memory.
type TargetTool struct {
	Name       string
	Type       string // "editor" | "cli"
	ID         string // "cursor" | "vscode" | "zed" | "claude-code" | "opencode" | "codex" | "antigravity" | "pi"
	Auto       bool   // True if we can configure it automatically, False if manual instructions are needed
	ConfigPath string
}

// readJSONConfig reads a JSON (or JSONC when allowComments is true) file into
// a map. Missing or empty files return an empty map. Malformed JSON returns an
// error so callers never overwrite a user's existing configuration.
func readJSONConfig(configPath string, allowComments bool) (map[string]interface{}, error) {
	content, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return make(map[string]interface{}), nil
		}
		return nil, err
	}
	raw := string(content)
	if allowComments {
		raw = stripComments(raw)
	}
	if strings.TrimSpace(raw) == "" {
		return make(map[string]interface{}), nil
	}
	var data map[string]interface{}
	if unmarshalErr := json.Unmarshal([]byte(raw), &data); unmarshalErr != nil {
		return nil, fmt.Errorf("failed to parse %s: %w", configPath, unmarshalErr)
	}
	if data == nil {
		data = make(map[string]interface{})
	}
	return data, nil
}

// writeMCPServersFile merges the sv-memory entry into a JSON file whose shape
// is { "mcpServers": { <name>: {command, args} } }. Existing servers are
// preserved. Used by configureClaude, configureCursor, and configurePi.
func writeMCPServersFile(configPath string, execPath string) error {
	return writeMCPServersFileWithArgs(configPath, execPath, []string{"mcp"})
}

func writeMCPServersFileWithArgs(configPath string, execPath string, args []string) error {
	dir := filepath.Dir(configPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	data, err := readJSONConfig(configPath, false)
	if err != nil {
		return err
	}

	mcpServersRaw, exists := data["mcpServers"]
	var mcpServers map[string]interface{}
	if exists {
		if val, ok := mcpServersRaw.(map[string]interface{}); ok {
			mcpServers = val
		}
	}
	if mcpServers == nil {
		mcpServers = make(map[string]interface{})
	}

	mcpServers["sv-memory"] = map[string]interface{}{
		"command": execPath,
		"args":    args,
	}

	data["mcpServers"] = mcpServers

	newData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(configPath, newData, 0644)
}

// ConfigureCursor writes the project-local Cursor MCP config
// (.cursor/mcp.json) so the sv-memory server is registered automatically.
func ConfigureCursor(projPath string, execPath string) (string, error) {
	configPath := filepath.Join(projPath, ".cursor", "mcp.json")
	if err := writeMCPServersFileWithArgs(configPath, execPath, []string{"mcp", "--project", filepath.Clean(projPath)}); err != nil {
		return "", err
	}
	return configPath, nil
}

// ConfigurePi writes the project-local Pi coding-agent MCP config (.pi/mcp.json)
// so the sv-memory server is registered automatically. Pi reads this file for
// project-scoped servers (after the project is trusted) and reads AGENTS.md
// natively.
func ConfigurePi(projPath string, execPath string) (string, error) {
	configPath := filepath.Join(projPath, ".pi", "mcp.json")
	if err := writeMCPServersFileWithArgs(configPath, execPath, []string{"mcp", "--project", filepath.Clean(projPath)}); err != nil {
		return "", err
	}
	return configPath, nil
}

// ConfigureCodex writes the project-local Codex MCP config (.codex/config.toml)
// so the sv-memory server is registered automatically. Codex reads project
// config.toml for trusted projects and injects the MCP server instructions.
func ConfigureCodex(projPath string, execPath string) (string, error) {
	configPath := filepath.Join(projPath, ".codex", "config.toml")
	if err := configureCodex(configPath, execPath, filepath.Clean(projPath)); err != nil {
		return "", err
	}
	return configPath, nil
}

// WriteJSONMCPServers writes the sv-memory entry into any JSON file shaped
// { "mcpServers": {...} } (project .mcp.json for Claude Code, etc.),
// preserving existing servers. It is the public counterpart of the unexported
// writeMCPServersFile helper.
func WriteJSONMCPServers(configPath string, execPath string) error {
	return writeMCPServersFile(configPath, execPath)
}

// WriteJSONMCPServersWithArgs is like WriteJSONMCPServers but allows specifying
// explicit CLI arguments (e.g. ["mcp", "--project", "<projPath>"]).
func WriteJSONMCPServersWithArgs(configPath string, execPath string, args []string) error {
	return writeMCPServersFileWithArgs(configPath, execPath, args)
}

// IsGlobalMCPConfigured checks whether sv-memory is registered in the given
// tool's global MCP configuration file and returns the resolved config path.
func IsGlobalMCPConfigured(toolID string) (bool, string) {
	var path string
	switch toolID {
	case "opencode", "antigravity", "codex":
		path = resolveConfigPath(toolID)
	case "claude-code":
		if home, err := os.UserHomeDir(); err == nil {
			path = filepath.Join(home, ".claude.json")
		}
	default:
		return false, ""
	}
	if path == "" {
		return false, ""
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return false, path
	}
	return strings.Contains(string(b), "sv-memory"), path
}
func resolveConfigPath(toolID string) string {
	home, _ := os.UserHomeDir()
	var candidates []string

	switch toolID {
	case "zed":
		candidates = []string{
			filepath.Join(home, ".config", "zed", "settings.json"),
			filepath.Join(home, "Library", "Application Support", "Zed", "settings.json"),
		}
	case "opencode":
		candidates = []string{
			filepath.Join(home, ".config", "opencode", "opencode.json"),
			filepath.Join(home, ".config", "opencode", "opencode.jsonc"),
		}
	case "codex":
		candidates = []string{
			filepath.Join(home, ".codex", "config.toml"),
		}
	case "antigravity":
		candidates = []string{
			filepath.Join(home, ".gemini", "config", "mcp_config.json"),
			filepath.Join(home, ".gemini", "antigravity-cli", "mcp_config.json"),
			filepath.Join(home, ".config", "antigravity-cli", "mcp_config.json"),
			filepath.Join(home, ".antigravity-cli", "mcp_config.json"),
		}
	default:
		return ""
	}

	// 1. Return the first file candidate that already exists
	for _, path := range candidates {
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}

	// 2. Return path where the parent directory exists
	for _, path := range candidates {
		dir := filepath.Dir(path)
		if _, err := os.Stat(dir); err == nil {
			return path
		}
	}

	// 3. Fallback to default first candidate path
	if len(candidates) > 0 {
		return candidates[0]
	}
	return ""
}

// GetPredefinedEditors returns the manual + auto list of editors.
func GetPredefinedEditors() []TargetTool {
	return []TargetTool{
		{Name: "Cursor", Type: "editor", ID: "cursor", Auto: false},
		{Name: "VS Code", Type: "editor", ID: "vscode", Auto: false},
		{Name: "Zed Editor", Type: "editor", ID: "zed", Auto: true, ConfigPath: resolveConfigPath("zed")},
	}
}

// GetPredefinedCLIs returns the manual + auto list of CLIs.
func GetPredefinedCLIs() []TargetTool {
	return []TargetTool{
		{Name: "Claude Code", Type: "cli", ID: "claude-code", Auto: true},
		{Name: "OpenCode", Type: "cli", ID: "opencode", Auto: true, ConfigPath: resolveConfigPath("opencode")},
		{Name: "Antigravity CLI (agy)", Type: "cli", ID: "antigravity", Auto: true, ConfigPath: resolveConfigPath("antigravity")},
		{Name: "Codex", Type: "cli", ID: "codex", Auto: true, ConfigPath: resolveConfigPath("codex")},
		{Name: "Pi", Type: "cli", ID: "pi", Auto: false},
	}
}

// ConfigResult returns the details of a target configuration execution.
func ConfigureTargetTool(tool TargetTool) (bool, string, error) {
	execPath, err := os.Executable()
	if err != nil {
		return false, "", fmt.Errorf("failed to detect current executable path: %w", err)
	}
	execPath = filepath.Clean(execPath)

	if !tool.Auto {
		return false, manualTargetInstructions(tool.ID, execPath), nil
	}
	return autoConfigureTarget(tool, execPath)
}

// manualTargetInstructions returns the manual setup guidance for a tool that
// cannot be configured automatically.
func manualTargetInstructions(toolID, execPath string) string {
	switch toolID {
	case "cursor":
		return fmt.Sprintf("Open Cursor -> Features -> MCP -> click 'Add New MCP Server'.\n      * Name: sv-memory\n      * Type: command\n      * Command: %s mcp", execPath)
	case "vscode":
		return fmt.Sprintf("Open the MCP plugin configuration you use (e.g. Cline or Roo Code):\n      * Add a new server with the Command: %s\n      * With the Arguments: [\"mcp\"]", execPath)
	case "pi":
		return "Run 'sv-memory init --agent pi' in the project to write the .pi/mcp.json MCP config and inject AGENTS.md."
	case "codex":
		return "Run 'sv-memory init --agent codex' in the project to write the .codex/config.toml MCP config and inject AGENTS.md."
	default:
		return "Manual configuration required in your editor."
	}
}

// autoConfigureTarget writes the MCP configuration for an auto-configurable tool.
func autoConfigureTarget(tool TargetTool, execPath string) (bool, string, error) {
	switch tool.ID {
	case "zed":
		return configuredResult(configureZed(tool.ConfigPath, execPath), tool.ConfigPath)
	case "antigravity":
		return configuredResult(configureClaude(tool.ConfigPath, execPath), tool.ConfigPath)
	case "opencode":
		return configuredResult(configureOpenCode(tool.ConfigPath, execPath), tool.ConfigPath)
	case "codex":
		return configuredResult(configureCodex(tool.ConfigPath, execPath, ""), tool.ConfigPath)
	case "claude-code":
		return configureClaudeCodeCLI(execPath)
	default:
		return false, "", fmt.Errorf("unknown auto-configuration ID: %s", tool.ID)
	}
}

func configuredResult(err error, configPath string) (bool, string, error) {
	if err != nil {
		return false, "", err
	}
	return true, "Configured automatically at " + configPath, nil
}

// configureClaudeCodeCLI registers the MCP server through `claude mcp add` when
// the Claude CLI is available, falling back to manual instructions otherwise.
func configureClaudeCodeCLI(execPath string) (bool, string, error) {
	if _, lookErr := exec.LookPath("claude"); lookErr != nil {
		msg := fmt.Sprintf("Claude Code was not detected in your PATH. Add it manually by running:\n      claude mcp add sv-memory --scope user --transport stdio -- %s mcp", execPath)
		return false, msg, nil
	}

	cmd := exec.Command("claude", "mcp", "add", "sv-memory", "--scope", "user", "--transport", "stdio", "--", execPath, "mcp")
	output, err := cmd.CombinedOutput()
	if err != nil && strings.Contains(strings.ToLower(string(output)), "already exists") {
		rmCmd := exec.Command("claude", "mcp", "remove", "sv-memory", "--scope", "user")
		_, _ = rmCmd.CombinedOutput()
		cmd = exec.Command("claude", "mcp", "add", "sv-memory", "--scope", "user", "--transport", "stdio", "--", execPath, "mcp")
		output, err = cmd.CombinedOutput()
	}
	if err != nil {
		return false, "", fmt.Errorf("failed executing claude command (%s): %w", string(output), err)
	}
	return true, "Configured automatically via the 'claude mcp add' command", nil
}

func configureClaude(configPath string, execPath string) error {
	return writeMCPServersFile(configPath, execPath)
}

func configureZed(configPath string, execPath string) error {
	dir := filepath.Dir(configPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	data, err := readJSONConfig(configPath, true)
	if err != nil {
		return err
	}

	contextServersRaw, exists := data["context_servers"]
	var contextServers map[string]interface{}
	if exists {
		if val, isMap := contextServersRaw.(map[string]interface{}); isMap {
			contextServers = val
		}
	}
	if contextServers == nil {
		contextServers = make(map[string]interface{})
	}

	contextServers["sv-memory"] = map[string]interface{}{
		"command": execPath,
		"args":    []string{"mcp"},
	}

	data["context_servers"] = contextServers

	if legacyRaw, hasLegacy := data["mcp_servers"]; hasLegacy {
		if legacy, isLegacyMap := legacyRaw.(map[string]interface{}); isLegacyMap {
			delete(legacy, "sv-memory")
			if len(legacy) == 0 {
				delete(data, "mcp_servers")
			}
		}
	}

	newData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(configPath, newData, 0644)
}

func stripComments(input string) string {
	cs := &commentStripper{}
	runes := []rune(input)
	for i := 0; i < len(runes); i++ {
		i = cs.step(runes, i)
	}
	return cs.out.String()
}

// commentStripper removes // line and /* */ block comments outside JSON strings.
type commentStripper struct {
	out            strings.Builder
	inString       bool
	inLineComment  bool
	inBlockComment bool
}

// step consumes runes[i] and returns the index of the last rune consumed, so the
// caller can skip characters such as the second rune of a comment delimiter.
func (cs *commentStripper) step(runes []rune, i int) int {
	switch {
	case cs.inLineComment:
		cs.stepLineComment(runes[i])
		return i
	case cs.inBlockComment:
		return cs.stepBlockComment(runes, i)
	case cs.inString:
		cs.stepString(runes[i])
		return i
	default:
		return cs.stepNormal(runes, i)
	}
}

func (cs *commentStripper) stepLineComment(r rune) {
	if r == '\n' {
		cs.inLineComment = false
		cs.out.WriteRune(r)
	}
}

func (cs *commentStripper) stepBlockComment(runes []rune, i int) int {
	if runes[i] == '*' && i+1 < len(runes) && runes[i+1] == '/' {
		cs.inBlockComment = false
		return i + 1
	}
	return i
}

func (cs *commentStripper) stepString(r rune) {
	if r == '"' && !cs.escaped() {
		cs.inString = false
	}
	cs.out.WriteRune(r)
}

// escaped reports whether the last written character is preceded by an odd
// number of backslashes.
func (cs *commentStripper) escaped() bool {
	s := cs.out.String()
	escaped := false
	for j := len(s) - 1; j >= 0 && s[j] == '\\'; j-- {
		escaped = !escaped
	}
	return escaped
}

func (cs *commentStripper) stepNormal(runes []rune, i int) int {
	r := runes[i]
	if r == '"' {
		cs.inString = true
		cs.out.WriteRune(r)
		return i
	}
	if r == '/' && i+1 < len(runes) {
		switch runes[i+1] {
		case '/':
			cs.inLineComment = true
			return i + 1
		case '*':
			cs.inBlockComment = true
			return i + 1
		}
	}
	cs.out.WriteRune(r)
	return i
}

func configureOpenCode(configPath string, execPath string) error {
	dir := filepath.Dir(configPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	data, err := readJSONConfig(configPath, true)
	if err != nil {
		return err
	}

	mcpRaw, exists := data["mcp"]
	var mcp map[string]interface{}
	if exists {
		if val, ok := mcpRaw.(map[string]interface{}); ok {
			mcp = val
		}
	}
	if mcp == nil {
		mcp = make(map[string]interface{})
	}

	var servers map[string]interface{}
	if serversRaw, ok := mcp["servers"]; ok {
		if val, ok := serversRaw.(map[string]interface{}); ok {
			servers = val
		}
	}
	if servers == nil {
		servers = make(map[string]interface{})
	}

	servers["sv-memory"] = map[string]interface{}{
		"type":    "local",
		"command": []string{execPath, "mcp"},
	}
	mcp["servers"] = servers
	delete(mcp, "sv-memory")

	data["mcp"] = mcp
	ensureOpenCodeInstruction(data, ".sv-memory/conventions.md")

	newData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(configPath, newData, 0644)
}

func ensureOpenCodeInstruction(data map[string]interface{}, entry string) {
	var list []interface{}
	if existing, ok := data["instructions"].([]interface{}); ok {
		list = existing
	}
	for _, item := range list {
		if s, ok := item.(string); ok && s == entry {
			return
		}
	}
	data["instructions"] = append(list, entry)
}

// ShowBanner prints the SV Tech styled ASCII logo and version details.
func ShowBanner() {
	cHex := "\x1b[38;2;0;176;194m"
	reset := "\x1b[39m"

	logo := []string{
		"  ███████╗██╗   ██╗    ████████╗███████╗ ██████╗██╗  ██╗",
		"  ██╔════╝██║   ██║    ╚══██╔══╝██╔════╝██╔════╝██║  ██║",
		"  ███████╗██║   ██║       ██║   █████╗  ██║     ███████║",
		"  ╚════██║╚██╗ ██╔╝       ██║   ██╔══╝  ██║     ██╔══██║",
		"  ███████║ ╚████╔╝        ██║   ███████╗╚██████╗██║  ██║",
		"  ╚══════╝  ╚═══╝         ╚═╝   ╚══════╝ ╚═════╝╚═╝  ╚═╝",
	}

	boxW := 66
	contentW := boxW - 2

	topEdge := "╔" + strings.Repeat("═", contentW) + "╗"
	bottomEdge := "╚" + strings.Repeat("═", contentW) + "╝"
	emptyLine := "║" + strings.Repeat(" ", contentW) + "║"

	fmt.Println(cHex + topEdge + reset)
	fmt.Println(cHex + emptyLine + reset)

	for _, line := range logo {
		fmt.Printf("%s║  %s      ║%s\n", cHex, line, reset)
	}

	fmt.Println(cHex + emptyLine + reset)

	// Center lines
	printCenter := func(text string) {
		pad := contentW - len(text)
		left := pad / 2
		right := pad - left
		fmt.Printf("%s║%s%s%s║%s\n", cHex, strings.Repeat(" ", left), text, strings.Repeat(" ", right), reset)
	}

	printCenter("SV Memory")
	printCenter("Context Memory & Code Graph Builder")
	printCenter("Prevent context amnesia in your workspace")

	fmt.Println(cHex + emptyLine + reset)
	fmt.Println(cHex + bottomEdge + reset)
	fmt.Println()
}

func configureCodex(configPath string, execPath string, projectDir string) error {
	dir := filepath.Dir(configPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	var content string
	if _, err := os.Stat(configPath); err == nil {
		b, err := os.ReadFile(configPath)
		if err != nil {
			return err
		}
		content = string(b)
	}

	// Check if [mcp_servers.sv-memory] block already exists
	re := regexp.MustCompile(`(?s)\[mcp_servers\.sv-memory\].*?(\n\s*\n|\n*$)`)
	argsLine := `args = ["mcp"]`
	if projectDir != "" {
		argsLine = fmt.Sprintf(`args = ["mcp", "--project", %q]`, projectDir)
	}
	newBlock := fmt.Sprintf("[mcp_servers.sv-memory]\ncommand = %q\n%s", execPath, argsLine)

	if re.MatchString(content) {
		content = re.ReplaceAllString(content, newBlock+"\n")
	} else {
		if len(content) > 0 && !strings.HasSuffix(content, "\n") {
			content += "\n"
		}
		content += "\n" + newBlock + "\n"
	}

	return os.WriteFile(configPath, []byte(content), 0644)
}
