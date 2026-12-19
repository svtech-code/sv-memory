package main

import (
	"context"
	"crypto/md5"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/svtech-code/sv-memory/internal/config"
	"github.com/svtech-code/sv-memory/internal/db"
	"github.com/svtech-code/sv-memory/internal/memory"
)

type claudeSessionStartResponse struct {
	AdditionalContext string `json:"additionalContext"`
}

var hooksClaudeSessionStartCmd = &cobra.Command{
	Use:    "claude-session-start",
	Short:  "Handle Claude Code SessionStart hook without python3",
	Hidden: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runClaudeSessionStart(os.Stdout, os.Getenv("CLAUDE_PROJECT_DIR"))
	},
}

func runClaudeSessionStart(w io.Writer, projectDir string) error {
	ws := strings.TrimSpace(projectDir)
	if ws == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return nil
		}
		ws = cwd
	}
	if _, err := os.Stat(filepath.Join(ws, config.ProjectMarkerDir)); err != nil {
		return nil
	}

	cfg, err := config.LoadConfig(ws)
	if err != nil || !cfg.Active() {
		return nil
	}

	clearClaudeSessionFlags(ws)

	database, err := db.InitDB(cfg.DBPath)
	if err != nil {
		return nil
	}
	defer database.Close()
	_ = db.MigrateProjectID(database, cfg.LegacyProjectID, cfg.ProjectID, cfg.ProjName, cfg.ProjPath)

	if cfg.Settings.StaleSessionHours > 0 {
		_, _ = memory.CloseStaleSessions(database, cfg.ProjectID, time.Duration(cfg.Settings.StaleSessionHours)*time.Hour)
	}

	ctx := buildClaudeSessionContext(database, cfg.ProjectID, ws)
	if ctx == "" {
		return nil
	}
	return writeJSONLine(w, claudeSessionStartResponse{AdditionalContext: ctx})
}

func buildClaudeSessionContext(database *sql.DB, projectID, ws string) string {
	active, actErr := memory.GetActiveSession(database, projectID)
	if actErr == nil && active != nil {
		notice := fmt.Sprintf("Session %s is already active (auto-managed by the sv-memory hook). Do not call sv_mem_session_start.", active.ID)
		if digest := loadAgyConventionsOrBundle(database, projectID); digest != "" {
			return notice + "\n\n" + digest
		}
		return notice
	}

	session, startErr := memory.StartSession(database, projectID, "", ws)
	if startErr != nil || session == nil {
		return ""
	}
	bundle, bErr := memory.GetAutoBootBundle(context.Background(), database, projectID, memory.AutoBootOptions{})
	if bErr != nil || strings.TrimSpace(bundle) == "" {
		return fmt.Sprintf("Session %s is auto-managed by the sv-memory hook — do not call sv_mem_session_start. Use sv_mem_session_end when done.", session.ID)
	}
	return "Session is auto-managed by the sv-memory hook — do not call sv_mem_session_start. Use sv_mem_session_end when done.\n\n" + bundle
}

// clearClaudeSessionFlags removes per-session strict/write flag files created by
// claude-code-strict.sh so the graph-first redirect and write nudge fire again
// in the new session.
func clearClaudeSessionFlags(ws string) {
	raw := []byte(ws + "\n")
	md5Sum := md5.Sum(raw)
	shaSum := sha256.Sum256(raw)
	for _, key := range []string{hex.EncodeToString(md5Sum[:]), hex.EncodeToString(shaSum[:])} {
		_ = os.Remove(filepath.Join(os.TempDir(), ".sv-memory-strict-"+key))
		_ = os.Remove(filepath.Join(os.TempDir(), ".sv-memory-write-"+key))
	}
}
