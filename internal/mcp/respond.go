package mcp

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/svtech-code/sv-memory/internal/config"
	"github.com/svtech-code/sv-memory/internal/memory"
)

// similarCheckTimeout bounds how long a save waits for the similar-memories
// hint. The search is best-effort; exceeding this budget just omits the hint.
const similarCheckTimeout = 200 * time.Millisecond

// truncateField shortens a string to maxChars with a truncation notice. It
// delegates to memory.TruncateText (rune-safe) so all truncation in the tool
// responses shares one implementation.
func truncateField(s string, maxChars int) string {
	return memory.TruncateText(s, maxChars)
}

// resolveTokenBudget returns the token budget for a tool response. An explicit
// per-tool token_budget argument wins when positive; otherwise the supplied
// default applies (from Settings.MaxResponseTokens, where 0 = unlimited).
func resolveTokenBudget(explicit string, defaultBudget int) int {
	budget := 0
	if explicit != "" {
		if t, convErr := strconv.Atoi(explicit); convErr == nil && t > 0 {
			budget = t
		}
	}
	if budget <= 0 {
		budget = defaultBudget
	}
	if budget < 0 {
		budget = 0
	}
	return budget
}

// truncateToTokenBudget caps a built response to roughly tokenBudget tokens
// (chars/4) when it exceeds that limit. Truncation cuts at the last newline so
// lines stay intact, and a notice explains how to get the full output.
func truncateToTokenBudget(responseText string, tokenBudget int) string {
	if tokenBudget <= 0 || len(responseText) <= tokenBudget*4 {
		return responseText
	}
	maxChars := tokenBudget * 4
	truncated := responseText[:maxChars]
	if lastNewline := strings.LastIndex(truncated, "\n"); lastNewline > 0 {
		truncated = truncated[:lastNewline]
	}
	return fmt.Sprintf(
		"[!] Response truncated to ~%d tokens (~%d chars) of estimated %d total. Narrow the query or increase token_budget.\n\n%s",
		tokenBudget, maxChars, len(responseText)/4, truncated)
}

// respond wraps a text response with the shared token-budget truncation. The
// per-call token_budget argument wins; otherwise the global default applies.
// It also accrues the estimated token count (chars/4) of the final text into
// the session token ledger so sv_mem_stats can report context injected so far.
func (s *Server) respond(req mcp.CallToolRequest, text string) *mcp.CallToolResult {
	if prefix := s.ensureSessionAutoBoot(req.Params.Name); prefix != "" {
		text = prefix + text
	}
	if !isSessionLifecycleTool(req.Params.Name) && !isSpecLifecycleTool(req.Params.Name) {
		if anchor := s.getActivePlanAnchorCached(); anchor != "" {
			text += "\n" + anchor
		}
	}
	final := truncateToTokenBudget(text, resolveTokenBudget(req.GetString("token_budget", ""), s.cfg.Settings.MaxResponseTokens))
	s.sessionTokens.Add(int64(len(final) / 4))
	return mcp.NewToolResultText(final)
}

// autoBootMiddleware runs the lazy session auto-boot check before every tool
// handler, so tools that do not build their response through respond (for
// example sv_mem_capture_passive or sv_mem_judge) still start a session. It
// prepends the one-time banner to the first non-error text result.
func (s *Server) autoBootMiddleware(next server.ToolHandlerFunc) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		prefix := s.ensureSessionAutoBoot(req.Params.Name)
		res, err := next(ctx, req)
		if prefix != "" && res != nil && !res.IsError {
			prependTextContent(res, prefix)
		}
		return res, err
	}
}

// prependTextContent prepends prefix to the first text content block of a tool
// result, leaving non-text blocks and the rest of the result untouched.
func prependTextContent(res *mcp.CallToolResult, prefix string) {
	for i, content := range res.Content {
		if text, ok := content.(mcp.TextContent); ok {
			text.Text = prefix + text.Text
			res.Content[i] = text
			return
		}
	}
}

// isSessionLifecycleTool reports whether toolName manages the session
// lifecycle directly and therefore should not trigger lazy auto-boot.
func isSessionLifecycleTool(toolName string) bool {
	switch toolName {
	case "sv_mem_session_start", "sv_mem_session_end", "sv_mem_session_summary", "sv_mem_context":
		return true
	default:
		return false
	}
}

func isSpecLifecycleTool(toolName string) bool {
	switch toolName {
	case "sv_spec_list", "sv_spec_get", "sv_propose_spec", "sv_update_spec", "sv_validate_decision", "sv_commit_spec":
		return true
	default:
		return false
	}
}

// markSessionBooted marks the server session as booted and resets per-session
// tool chaining trackers. Called when sv_mem_session_start runs explicitly or
// when lazy auto-boot starts a session.
func (s *Server) markSessionBooted() {
	s.sessionBooted.Store(true)
	s.usedMemSearch.Store(false)
	s.usedGraphExplore.Store(false)
	s.usedSpecFlow.Store(false)
}

// ensureSessionAutoBoot lazily starts an active session on the first non-session
// tool call when neither a platform hook nor sv_mem_session_start has started
// one. What it injects is controlled by autoboot_mode: "conventions" (default)
// prepends a compact authoritative-conventions digest so agents on hook-less
// clients apply project conventions without the full bundle; "banner" injects
// only the notice (token-max economy); "full" injects the complete Auto-Boot
// bundle. It always guarantees an active session in SQLite immediately.
func (s *Server) ensureSessionAutoBoot(toolName string) string {
	if isSessionLifecycleTool(toolName) || s.sessionBooted.Load() {
		return ""
	}
	s.autoBootMu.Lock()
	defer s.autoBootMu.Unlock()
	if s.sessionBooted.Load() {
		return ""
	}
	s.markSessionBooted()

	if s.pool == nil || s.cfg == nil {
		return ""
	}

	staleHours := s.cfg.Settings.StaleSessionHours
	if staleHours > 0 {
		_, _ = memory.CloseStaleSessions(s.pool.Writer, s.cfg.ProjectID, time.Duration(staleHours)*time.Hour)
	}

	// A pre-existing active session started within the last 5 minutes was
	// almost certainly created by a platform hook (Claude Code / Antigravity)
	// that already injected the bundle into the current turn. Older active
	// sessions are orphaned from a prior conversation without SessionEnd, so a
	// fresh MCP process still injects the configured conventions digest.
	if active, err := memory.GetActiveSession(s.pool.Reader, s.cfg.ProjectID); err == nil && active != nil {
		if time.Since(active.StartedAt) < 5*time.Minute {
			return ""
		}
		s.lazySessionID = active.ID
		_ = memory.SyncConventionsProjection(s.pool.Reader, s.cfg.ProjectID, s.cfg.ProjPath)
		return s.autoBootInjection(active)
	}

	session, err := memory.StartSession(s.pool.Writer, s.cfg.ProjectID, "", s.cfg.ProjPath)
	if err != nil || session == nil {
		return ""
	}
	s.lazySessionID = session.ID
	_ = memory.SyncConventionsProjection(s.pool.Reader, s.cfg.ProjectID, s.cfg.ProjPath)
	return s.autoBootInjection(session)
}

// autoBootInjection renders the content injected on lazy auto-boot according to
// autoboot_mode: a compact conventions digest (default), the one-line notice
// only (banner), or the complete Auto-Boot bundle (full). Extracted from
// ensureSessionAutoBoot to keep that function within the cyclomatic-complexity
// budget.
func (s *Server) autoBootInjection(session *memory.Session) string {
	switch s.cfg.Settings.AutoBootMode {
	case config.AutoBootModeFull:
		if bundle, bErr := memory.GetAutoBootBundle(context.Background(), s.pool.Reader, s.cfg.ProjectID, memory.AutoBootOptions{}); bErr == nil && bundle != "" {
			return s.autoBootNotice(session, true) + bundle + "\n\n"
		}
		return s.autoBootNotice(session, false)
	case config.AutoBootModeBanner:
		return s.autoBootNotice(session, false)
	default: // config.AutoBootModeConventions
		if digest, dErr := s.getConventionsDigestCached(); dErr == nil && digest != "" {
			return s.autoBootNotice(session, true) + digest + "\n\n"
		}
		return s.autoBootNotice(session, false)
	}
}

func (s *Server) getConventionsDigestCached() (string, error) {
	s.digestMu.RLock()
	if s.cachedDigestValid {
		d := s.cachedDigest
		s.digestMu.RUnlock()
		return d, nil
	}
	s.digestMu.RUnlock()

	digest, err := memory.GetConventionsDigest(s.pool.Reader, s.cfg.ProjectID)
	if err != nil {
		return "", err
	}
	s.digestMu.Lock()
	s.cachedDigest = digest
	s.cachedDigestValid = true
	s.digestMu.Unlock()
	return digest, nil
}

func (s *Server) invalidateConventionsDigest() {
	s.digestMu.Lock()
	s.cachedDigestValid = false
	s.cachedDigest = ""
	s.digestMu.Unlock()
}

func (s *Server) getActivePlanAnchorCached() string {
	if s.pool == nil || s.pool.Reader == nil || s.cfg == nil {
		return ""
	}
	s.planAnchorMu.RLock()
	if s.cachedPlanValid {
		anchor := s.cachedPlanAnchor
		s.planAnchorMu.RUnlock()
		return anchor
	}
	s.planAnchorMu.RUnlock()

	anchor, err := memory.GetActivePlanAnchor(s.pool.Reader, s.cfg.ProjectID)
	if err != nil {
		return ""
	}
	s.planAnchorMu.Lock()
	s.cachedPlanAnchor = anchor
	s.cachedPlanValid = true
	s.planAnchorMu.Unlock()
	return anchor
}

func (s *Server) invalidatePlanAnchor() {
	s.planAnchorMu.Lock()
	s.cachedPlanValid = false
	s.cachedPlanAnchor = ""
	s.planAnchorMu.Unlock()
}

// autoBootNotice renders the one-line Auto-Boot header. When conventions follow,
// it tells the agent they are authoritative; otherwise it points to
// sv_mem_session_start for the full bundle.
func (s *Server) autoBootNotice(session *memory.Session, withConventions bool) string {
	sessionNote := "Session auto-started"
	if session != nil && session.ID != "" {
		sessionNote = fmt.Sprintf("Session `%s` auto-started", session.ID)
	}
	if withConventions {
		return fmt.Sprintf("> **[sv-memory Auto-Boot]** %s. The project conventions below are authoritative — apply them without waiting for the user to restate them. Call `sv_mem_session_start` for the full bundle and `sv_mem_session_end` when done.\n\n", sessionNote)
	}
	return fmt.Sprintf("> **[sv-memory Auto-Boot]** %s. Call `sv_mem_session_start` to load the Auto-Boot Context Bundle (project conventions) and `sv_mem_session_end` when done.\n\n", sessionNote)
}

// consumeLazySession returns and clears a session that was lazily auto-started
// by ensureSessionAutoBoot so an explicit sv_mem_session_start call reuses it
// instead of creating a duplicate session row. Explicit goal and directory
// arguments are persisted on the adopted session; empty values preserve the
// lazily recorded ones.
func (s *Server) consumeLazySession(goal, dir string) *memory.Session {
	s.autoBootMu.Lock()
	defer s.autoBootMu.Unlock()
	if s.lazySessionID == "" || s.pool == nil || s.cfg == nil {
		return nil
	}
	id := s.lazySessionID
	s.lazySessionID = ""
	active, err := memory.GetActiveSession(s.pool.Reader, s.cfg.ProjectID)
	if err != nil || active == nil || active.ID != id {
		return nil
	}

	newGoal, newDir := active.Goal, active.Directory
	if goal != "" {
		newGoal = goal
	}
	if dir != "" {
		newDir = dir
	}
	if newGoal != active.Goal || newDir != active.Directory {
		if _, execErr := s.pool.Writer.Exec(
			`UPDATE sessions SET goal = ?, directory = ? WHERE id = ?`, newGoal, newDir, id); execErr != nil {
			return active
		}
		active.Goal = newGoal
		active.Directory = newDir
	}
	return active
}

// nextStepAfterMemorySearch returns a 1-line adaptive guidance footer for
// sv_mem_search based on which tools have already been used in this session.
func (s *Server) nextStepAfterMemorySearch() string {
	s.usedMemSearch.Store(true)
	if !s.usedGraphExplore.Load() {
		return "\n*Next step: call `sv_mem_get(id=\"<id>\")` for full memory details, and `sv_graph_explore(path=\"<file|symbol>\")` (or `sv_graph_search`) BEFORE reading source files.*\n"
	}
	return "\n*Next step: call `sv_mem_get(id=\"<id>\")` for full memory details, or `sv_propose_spec` before changing behavior/architecture.*\n"
}

// nextStepAfterGraphExplore returns a 1-line adaptive guidance footer for
// sv_graph_explore based on which tools have already been used in this session.
func (s *Server) nextStepAfterGraphExplore() string {
	s.usedGraphExplore.Store(true)
	if !s.usedMemSearch.Load() {
		return "\n*Next step: call `sv_mem_search(query=\"...\")` to check past decisions/bugfixes on this topic, `sv_mem_get(id=\"<id>\")` to inspect a linked memory, or `sv_propose_spec` before changing behavior/architecture.*\n"
	}
	if !s.usedSpecFlow.Load() {
		return "\n*Next step: call `sv_mem_get(id=\"<id>\")` for full linked memory details, or start the Spec Cycle (`sv_spec_list` → `sv_propose_spec`) before changing behavior/architecture.*\n"
	}
	return ""
}

// nextStepAfterGraphSearch returns a 1-line adaptive guidance footer for
// sv_graph_search based on which tools have already been used in this session.
func (s *Server) nextStepAfterGraphSearch() string {
	if !s.usedMemSearch.Load() {
		return "\n*Next step: call `sv_graph_explore(path=\"<node1>,<node2>\")` for surgical source + call paths + blast radius (or `sv_graph_explain(node=\"<node>\")`), and `sv_mem_search(query=\"...\")` for past decisions.*\n"
	}
	return "\n*Next step: call `sv_graph_explore(path=\"<node1>,<node2>\")` for surgical source + call paths + blast radius, or `sv_graph_explain(node=\"<node>\")` / `sv_graph_query(path_or_node=\"<node>\")`.*\n"
}

// SessionEstimatedTokens returns the running estimate of tokens injected into
// the agent context since the last sv_mem_session_start (chars/4 heuristic).
func (s *Server) SessionEstimatedTokens() int64 {
	return s.sessionTokens.Load()
}

// ResetSessionTokens clears the session token ledger, called at session start
// so the Auto-Boot bundle becomes the first counted injection of the session.
func (s *Server) ResetSessionTokens() {
	s.sessionTokens.Store(0)
}
