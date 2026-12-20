package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/svtech-code/sv-memory/internal/config"
	"github.com/svtech-code/sv-memory/internal/db"
	"github.com/svtech-code/sv-memory/internal/memory"
)

type agyHookPayload struct {
	ConversationID string   `json:"conversationId"`
	WorkspacePaths []string `json:"workspacePaths"`
	InvocationNum  int      `json:"invocationNum"`
	ToolCall       struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments,omitempty"`
		Args      json.RawMessage `json:"args,omitempty"`
		Input     json.RawMessage `json:"input,omitempty"`
	} `json:"toolCall"`
}

type agySystemMessage struct {
	SystemMessage string `json:"systemMessage"`
}

type agyInjectStep struct {
	SystemMessage *agySystemMessage `json:"systemMessage,omitempty"`
}

type agyPreInvocationResponse struct {
	InjectSteps []agyInjectStep `json:"injectSteps,omitempty"`
}

type agyPreToolResponse struct {
	Decision string `json:"decision"`
	Reason   string `json:"reason,omitempty"`
}

var hooksAgyPreInvocationCmd = &cobra.Command{
	Use:    "agy-preinvocation",
	Short:  "Handle Antigravity PreInvocation hook payload on stdin",
	Hidden: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runAgyPreInvocation(os.Stdin, os.Stdout)
	},
}

var hooksAgyPreToolCmd = &cobra.Command{
	Use:    "agy-pretool",
	Short:  "Handle Antigravity PreToolUse hook payload on stdin",
	Hidden: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		strict, _ := cmd.Flags().GetBool("strict")
		return runAgyPreTool(os.Stdin, os.Stdout, strict)
	},
}

func runAgyPreInvocation(r io.Reader, w io.Writer) error {
	payload := readAgyPayload(r)
	ws := resolveAgyWorkspace(payload)
	if ws == "" {
		return writeJSONLine(w, agyPreInvocationResponse{})
	}

	stateFile := agyStatePath(".sv-memory-agy-boot-", payload.ConversationID, ws)
	var msg string
	if !agyFileExists(stateFile) {
		_ = os.WriteFile(stateFile, nil, 0600)
		config.ClearGraphUsedMarker(ws)
		msg = agyFirstInvocationMessage(ws)
	} else {
		msg = agyPeriodicNudgeMessage(ws, payload.InvocationNum)
	}

	if msg == "" {
		return writeJSONLine(w, agyPreInvocationResponse{})
	}
	return writeJSONLine(w, agyPreInvocationResponse{
		InjectSteps: []agyInjectStep{{SystemMessage: &agySystemMessage{SystemMessage: msg}}},
	})
}

const agyGraphUsedWindow = 30 * time.Minute

func runAgyPreTool(r io.Reader, w io.Writer, strict bool) error {
	if !strict || os.Getenv("SV_MEMORY_STRICT_DISABLE") != "" {
		return writeJSONLine(w, agyPreToolResponse{Decision: "allow"})
	}

	payload := readAgyPayload(r)
	ws := resolveAgyWorkspace(payload)
	if ws == "" || !isAgyReadTool(payload.ToolCall.Name) {
		return writeJSONLine(w, agyPreToolResponse{Decision: "allow"})
	}
	if shouldBypassAgyStrictPath(ws, extractAgyTargetPath(payload)) {
		return writeJSONLine(w, agyPreToolResponse{Decision: "allow"})
	}

	flagFile := agyStatePath(".sv-memory-agy-strict-", payload.ConversationID, ws)
	if !agyFileExists(flagFile) && config.WasGraphUsedRecently(ws, agyGraphUsedWindow) {
		_ = os.WriteFile(flagFile, nil, 0600)
		return writeJSONLine(w, agyPreToolResponse{Decision: "allow"})
	}
	if !agyFileExists(flagFile) {
		_ = os.WriteFile(flagFile, nil, 0600)
		return writeJSONLine(w, agyPreToolResponse{
			Decision: "deny",
			Reason:   "sv-memory (strict): this is your first source read in this conversation. Before reading source files directly, query the dependency graph (sv_graph_explore / sv_graph_search) and check past decisions with sv_mem_search. If sv-memory is not responding, re-run this read — it will be allowed now.",
		})
	}

	return writeJSONLine(w, agyPreToolResponse{Decision: "allow"})
}

func agyFirstInvocationMessage(ws string) string {
	cfg, database, err := openAgyProjectDB(ws)
	if err != nil {
		return ""
	}
	defer database.Close()

	if cfg.Settings.StaleSessionHours > 0 {
		_, _ = memory.CloseStaleSessions(database, cfg.ProjectID, time.Duration(cfg.Settings.StaleSessionHours)*time.Hour)
	}

	active, actErr := memory.GetActiveSession(database, cfg.ProjectID)
	if actErr == nil && active != nil {
		notice := fmt.Sprintf("Session %s is already active (auto-managed by the sv-memory hook). Do not call sv_mem_session_start.", active.ID)
		if digest := loadAgyConventionsOrBundle(database, cfg.ProjectID); digest != "" {
			return notice + "\n\n" + digest
		}
		return notice
	}

	session, startErr := memory.StartSession(database, cfg.ProjectID, "", ws)
	if startErr != nil || session == nil {
		return ""
	}
	bundle, bErr := memory.GetAutoBootBundle(context.Background(), database, cfg.ProjectID, memory.AutoBootOptions{})
	if bErr != nil || strings.TrimSpace(bundle) == "" {
		return fmt.Sprintf("Session %s is auto-managed by the sv-memory PreInvocation hook — do not call sv_mem_session_start. Use sv_mem_session_end when done.", session.ID)
	}
	return "Session is auto-managed by the sv-memory PreInvocation hook — do not call sv_mem_session_start. Use sv_mem_session_end when done.\n\n" + bundle
}

func loadAgyConventionsOrBundle(database *sql.DB, projectID string) string {
	if digest, err := memory.GetConventionsDigest(database, projectID); err == nil && strings.TrimSpace(digest) != "" {
		return digest
	}
	if bundle, err := memory.GetAutoBootBundle(context.Background(), database, projectID, memory.AutoBootOptions{}); err == nil {
		return strings.TrimSpace(bundle)
	}
	return ""
}

func agyPeriodicNudgeMessage(ws string, invocationNum int) string {
	nudgeEvery := agyNudgeInterval()
	if invocationNum <= 0 || invocationNum%nudgeEvery != 0 {
		return ""
	}
	cfg, database, err := openAgyProjectDB(ws)
	if err != nil {
		return ""
	}
	defer database.Close()

	stats, sErr := memory.ChangeStats(database, cfg.ProjectID)
	if sErr != nil {
		return ""
	}
	pending := stats[memory.ChangeStatusDraft] + stats[memory.ChangeStatusProposed] + stats[memory.ChangeStatusValidated]
	if pending == 0 {
		return ""
	}
	return "sv-memory: there are active spec changes. Before changing behavior, contracts, APIs or architecture, follow the Spec-Driven Decision Cycle (sv_spec_list -> sv_propose_spec -> sv_update_spec -> sv_validate_decision -> sv_commit_spec). Before reading or editing source, query sv_graph_explore (or sv_graph_search) and sv_mem_search."
}

func agyNudgeInterval() int {
	raw := strings.TrimSpace(os.Getenv("SV_MEMORY_AGY_NUDGE_EVERY"))
	if raw == "" {
		return 8
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return 8
	}
	return n
}

func openAgyProjectDB(ws string) (*config.Config, *sql.DB, error) {
	cfg, err := config.LoadConfig(ws)
	if err != nil {
		return nil, nil, err
	}
	if !cfg.Active() {
		return nil, nil, fmt.Errorf("sv-memory: %s is not active", cfg.ProjPath)
	}
	database, err := db.InitDB(cfg.DBPath)
	if err != nil {
		return nil, nil, err
	}
	_ = db.MigrateProjectID(database, cfg.LegacyProjectID, cfg.ProjectID, cfg.ProjName, cfg.ProjPath)
	return cfg, database, nil
}

func readAgyPayload(r io.Reader) agyHookPayload {
	var p agyHookPayload
	data, err := io.ReadAll(io.LimitReader(r, 1<<20))
	if err != nil || len(data) == 0 {
		return p
	}
	_ = json.Unmarshal(data, &p)
	return p
}

func resolveAgyWorkspace(p agyHookPayload) string {
	if len(p.WorkspacePaths) == 0 {
		return ""
	}
	ws := strings.TrimSpace(p.WorkspacePaths[0])
	if ws == "" {
		return ""
	}
	info, err := os.Stat(filepath.Join(ws, ".sv-memory"))
	if err != nil || !info.IsDir() {
		return ""
	}
	return ws
}

func isAgyReadTool(name string) bool {
	switch name {
	case "read_file", "view_file", "grep_search", "list_dir":
		return true
	default:
		return false
	}
}

var agyStrictPathKeys = []string{
	"Path", "path", "file_path", "AbsolutePath", "TargetFile", "DirectoryPath", "SearchPath",
}

func extractAgyTargetPath(p agyHookPayload) string {
	for _, raw := range []json.RawMessage{p.ToolCall.Arguments, p.ToolCall.Args, p.ToolCall.Input} {
		if len(raw) == 0 {
			continue
		}
		var obj map[string]interface{}
		if err := json.Unmarshal(raw, &obj); err != nil {
			var encoded string
			if sErr := json.Unmarshal(raw, &encoded); sErr == nil && encoded != "" {
				_ = json.Unmarshal([]byte(encoded), &obj)
			}
		}
		for _, k := range agyStrictPathKeys {
			if val, ok := obj[k].(string); ok && strings.TrimSpace(val) != "" {
				return strings.TrimSpace(val)
			}
		}
	}
	return ""
}

func canonicalPath(p string) string {
	clean := filepath.Clean(p)
	if resolved, err := filepath.EvalSymlinks(clean); err == nil {
		return resolved
	}
	var tail []string
	cur := clean
	for {
		parent := filepath.Dir(cur)
		if parent == cur {
			return clean
		}
		tail = append([]string{filepath.Base(cur)}, tail...)
		if resolved, err := filepath.EvalSymlinks(parent); err == nil {
			parts := append([]string{resolved}, tail...)
			return filepath.Join(parts...)
		}
		cur = parent
	}
}

func shouldBypassAgyStrictPath(ws, target string) bool {
	if target == "" {
		return false
	}
	absWS, err := filepath.Abs(ws)
	if err != nil {
		return false
	}
	absWS = canonicalPath(absWS)

	absTarget := target
	if !filepath.IsAbs(absTarget) {
		absTarget = filepath.Join(absWS, absTarget)
	}
	absTarget = canonicalPath(absTarget)

	rel, err := filepath.Rel(absWS, absTarget)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return true
	}

	switch strings.ToLower(filepath.Ext(absTarget)) {
	case ".md", ".markdown", ".json", ".jsonc", ".yaml", ".yml", ".toml", ".txt", ".env", ".gitignore", ".lock", ".csv", ".xml", ".ini", ".cfg":
		return true
	default:
		return false
	}
}

func agyStatePath(prefix, convID, ws string) string {
	key := convID
	if key == "" {
		key = ws
	}
	sum := sha256.Sum256([]byte(key))
	return filepath.Join(os.TempDir(), prefix+hex.EncodeToString(sum[:16]))
}

func agyFileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func writeJSONLine(w io.Writer, v interface{}) error {
	b, err := json.Marshal(v)
	if err != nil {
		_, wErr := fmt.Fprintln(w, "{}")
		return wErr
	}
	_, wErr := fmt.Fprintf(w, "%s\n", b)
	return wErr
}
