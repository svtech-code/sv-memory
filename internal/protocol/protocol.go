package protocol

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const protocolTemplate = `
<!-- SV-MEMORY:START -->
# SV-Memory Protocol Rules

## TL;DR — the non-negotiable workflow (any model, any client)

1. **Start:** call 'sv_mem_session_start' first and read its Auto-Boot bundle as authoritative context.
2. **Before any code:** call 'sv_graph_explore' (one call) then 'sv_mem_search'; only then read raw files.
3. **Obey:** the bundle's **Pinned memories** and **Standards & Conventions** are binding project rules — never ask the user to restate them.
4. **Clarify & plan:** if requirements or scope are ambiguous, ask clarifying questions BEFORE coding; once clear, run the Spec Cycle ('sv_spec_list' → 'sv_propose_spec' → 'sv_update_spec' → 'sv_validate_decision' → 'sv_commit_spec') with 'tasks' and stay on task.
5. **After a decision, bugfix, or convention:** call 'sv_mem_save' immediately.
6. **Finish:** call 'sv_mem_session_end' with a summary.

Tool names may be prefixed by your client — match by the 'sv_*' suffix (e.g. 'sv_graph_explore' → 'sv-memory_sv_graph_explore').

<CRITICAL_INSTRUCTIONS>
- **Tool-name resolution:** Match prefixed MCP tool names by their 'sv_*' suffix (e.g. 'sv-memory_sv_graph_explore' on OpenCode, 'mcp__sv-memory__sv_graph_explore' on Claude Code).
- **Authoritative conventions:** Auto-Boot **Pinned memories** and **Standards & Conventions** are authoritative project rules — apply them before writing code and MUST NOT ask the user to restate a convention.
- **Clarify & stay on task:** If requirements or scope are unclear, ask clarifying questions BEFORE editing code; follow the active spec's task checklist without drifting.
- YOU MUST ALWAYS call 'sv_mem_session_start' FIRST at session start (skip ONLY if a Claude Code or Antigravity hook already injected the bundle).
- YOU MUST NEVER use native grep/find/cat/read_file on indexed code — ALWAYS call 'sv_graph_explore' or 'sv_graph_search' first.
- YOU MUST ALWAYS call 'sv_mem_save' after design decisions, complex bugfixes, or conventions, and ALWAYS run 'sv_mem_search' before answering or proposing solutions.
- YOU MUST ALWAYS run the Spec-Driven Decision Cycle ('sv_propose_spec') BEFORE changing behavior or architecture.
</CRITICAL_INSTRUCTIONS>

## Session & Memory Workflow

- **Hook-managed on Claude Code / Antigravity:** hooks auto-start the session and inject the bundle; on OpenCode, Cursor, Codex, and Pi call 'sv_mem_session_start' yourself (and 'sv_mem_context' after compaction).
- **Progressive Disclosure:** 'sv_mem_search' (compact list) → 'sv_mem_get(id=...)' (full details). Call 'sv_mem_save' with kebab-case 'topic_key' (auto-derived for 'decision'/'standard'/'architecture'/'bugfix'); pin user workflow rules as 'standard/user-workflow-...' with 'pinned="true"', and track deferred ideas as 'idea' (prefix 'RESUELTO:' when done).
- **Any mode:** sv-memory tools only write to '.sv-memory/' and work in plan, build, or review mode.

## Graph — use it instead of grep/read on synced code:

- **Explore first (read-equivalent):** Call 'sv_graph_explore' BEFORE reading or grepping synced code — its surgical snippets treat it as already read and include call paths, blast radius, and linked memories. Use 'sv_graph_search' when symbol names are unknown, and 'sv_graph_diff(base_ref="HEAD")' before asking the user to commit.
- **Auto-sync:** 'sv_graph_explore' auto-refreshes the graph incrementally; never call 'sv_graph_sync' manually.

### Anti-patterns (don't):

- **Don't re-verify graph results with grep.**
- **Don't grep or read first** — ONE 'sv_graph_explore' replaces raw reads on indexed code.
- **Don't hand-reconstruct a flow** — pass comma-separated symbols to 'sv_graph_explore'.

## Spec-Driven Decision Cycle (MANDATORY before behavior/architecture changes):

Config/docs-only changes are exempt.
1. 'sv_spec_list()' — check pending changes.
2. 'sv_graph_explore(path="<file>", include_changes="true")' → 'sv_propose_spec(slug, title, what, where_path, requirements, tasks, capability_path)' (pre-flight PASS/WARN/BLOCK).
3. 'sv_spec_list(change_id="<slug>")' → implement → 'sv_update_spec(change_id, tasks)'.
4. 'sv_validate_decision(change_id)' → 5. 'sv_commit_spec(change_id)'.
- Lifecycle: 'draft' → 'proposed' → 'validated' → 'applied' (→ 'archived') | 'rejected'.
- **Spec Flow:** sv_spec_list, sv_propose_spec, sv_update_spec, sv_validate_decision, sv_commit_spec.
- **Spec Mirror (CLI):** 'sv-memory specs export | import <slug> | list | archive | capabilities' syncs '.sv-memory/specs/' and 'openspec/'.

## Tools & Repository Rules

- **Core tools (default tool_profile=core):** sv_mem_session_start, sv_mem_session_end, sv_mem_context, sv_mem_search, sv_mem_get, sv_mem_save, sv_mem_update, sv_graph_explore, sv_graph_search, sv_graph_diff, sv_spec_list, sv_propose_spec, sv_update_spec, sv_validate_decision, sv_commit_spec.
- **Extended / Full (tool_profile=standard|full or SV_MEMORY_FULL_TOOLS=1):** sv_graph_query, sv_graph_path, sv_graph_explain, sv_graph_god_nodes, sv_graph_communities, sv_spec_get, sv_mem_stats, sv_mem_timeline, sv_mem_pin, sv_mem_delete, sv_mem_review, sv_mem_compact, sv_mem_conflicts, sv_mem_judge, sv_mem_diagnose, sv_mem_compare, sv_mem_merge_projects, sv_graph_report, sv_graph_viz, sv_graph_merge, sv_graph_surprising_connections.
- **Commits:** Always propose Conventional Commits in English; NEVER run 'git add', 'git commit', or 'git push' autonomously.
<!-- SV-MEMORY:END -->
`

// InjectProtocol checks and injects sv-memory agent rules into target files.
func InjectProtocol(projPath string) ([]string, error) {
	targets := []string{"AGENTS.md", ".cursorrules"}
	var injectedFiles []string
	foundAny := false

	for _, target := range targets {
		filePath := filepath.Join(projPath, target)
		if _, err := os.Stat(filePath); err == nil {
			foundAny = true
			injected, err := injectToFile(filePath)
			if err != nil {
				return nil, fmt.Errorf("failed to inject to %s: %w", target, err)
			}
			if injected {
				injectedFiles = append(injectedFiles, target)
			}
		}
	}

	// If no existing files were found, create AGENTS.md in the root
	if !foundAny {
		agentsPath := filepath.Join(projPath, "AGENTS.md")
		err := os.WriteFile(agentsPath, []byte(strings.TrimSpace(protocolTemplate)+"\n"), 0644)
		if err != nil {
			return nil, fmt.Errorf("failed to create AGENTS.md: %w", err)
		}
		injectedFiles = append(injectedFiles, "AGENTS.md")
	}

	return injectedFiles, nil
}

func injectToFile(filePath string) (bool, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return false, err
	}

	const startMarker = "<!-- SV-MEMORY:START -->"
	const endMarker = "<!-- SV-MEMORY:END -->"

	strContent := string(content)
	if strings.Contains(strContent, startMarker) && strings.Contains(strContent, endMarker) {
		startIndex := strings.Index(strContent, startMarker)
		endIndex := strings.Index(strContent, endMarker) + len(endMarker)

		// Malformed block: an END marker appears before the START marker. Only
		// rewrite the region from START to the next END marker so the rest of
		// the file (user content outside the block) is preserved.
		if endIndex <= startIndex {
			nextEnd := strings.Index(strContent[startIndex+len(startMarker):], endMarker)
			if nextEnd < 0 {
				// Orphan START marker with no following END: insert the block
				// right after START, keeping everything else intact.
				insertAt := startIndex + len(startMarker)
				newContent := strContent[:insertAt] + "\n" + strings.TrimSpace(protocolTemplate) + "\n" + strContent[insertAt:]
				err = os.WriteFile(filePath, []byte(newContent), 0644)
				if err != nil {
					return false, err
				}
				return true, nil
			}
			endIndex = startIndex + len(startMarker) + nextEnd + len(endMarker)
		}

		oldBlock := strContent[startIndex:endIndex]
		newBlock := strings.TrimSpace(protocolTemplate)

		if oldBlock == newBlock {
			return false, nil
		}

		newContent := strContent[:startIndex] + newBlock + strContent[endIndex:]
		err = os.WriteFile(filePath, []byte(newContent), 0644)
		if err != nil {
			return false, err
		}
		return true, nil
	}

	// Append rules to the end of the file if no block exists
	divider := "\n\n"
	if len(strContent) == 0 || strings.HasSuffix(strContent, "\n") {
		divider = "\n"
	}

	newContent := strContent + divider + strings.TrimSpace(protocolTemplate) + "\n"
	err = os.WriteFile(filePath, []byte(newContent), 0644)
	if err != nil {
		return false, err
	}

	return true, nil
}
