---
name: sv-memory
description: >-
  Persistent architectural memory, decision tracking, and dependency graph for AI coding agents.
  Use before reading or modifying files, when making architectural decisions, or when fixing bugs.
---

# sv-memory

Persistent architectural memory and dependency graph for AI coding agents.

## Description

sv-memory provides two complementary capabilities:
- **sv_mem_search / sv_mem_get / sv_mem_timeline**: Retrieve past architectural decisions, bug fixes, standards, discussions, and progress journals from persistent memory.
- **sv_graph_explore / sv_graph_search / sv_graph_query / sv_graph_explain / sv_graph_diff**: Query the project's code dependency graph to understand module structure, relationships, and community clusters.

**Use graph tools before reading source files** to save tokens and get richer architectural awareness in fewer round-trips.

## Session Lifecycle

Manage a coding session to group memories and enable context recovery:

1. **Start:** Call `sv_mem_session_start` at the beginning of work. It returns an **Auto-Boot Context Bundle** (previous session summary, key decisions, standards, recent bugfixes, postmortems, recent Q&A, journals, top graph hubs) — use it as your starting context. On Antigravity the sv-memory `PreInvocation` hook auto-starts the session and injects this bundle before the model runs — if you see that header, do not call `sv_mem_session_start` again.
2. **Capture as you go:** Save knowledge with `sv_mem_save` as you work. Pass the `session_id` from the start call to associate memories with this session.
3. **Summary:** Before finishing, call `sv_mem_session_summary` with goal, discoveries, accomplished work, and next steps.
4. **End:** Call `sv_mem_session_end` to close the session.

After a compaction or context reset, call `sv_mem_context` to recover the last session state.

## Project conventions are authoritative

The Auto-Boot Context Bundle surfaces **Pinned memories** and **Standards & Conventions**. Treat them as binding project rules: apply them before writing code and never ask the user to restate a convention that is already recorded. If a recorded convention conflicts with the request, surface the conflict instead of silently ignoring it.

## Progressive Disclosure (save tokens)

Use the 3-layer pattern instead of dumping everything:
1. **Search:** `sv_mem_search` returns a compact list (IDs + titles + topic keys). ~30 tokens per result.
2. **Timeline:** `sv_mem_timeline(observation_id=...)` shows chronological context around a memory (with the central observation rationale).
3. **Get:** `sv_mem_get(id=...)` retrieves full content. Only drill down when you need deeper detail.

The top search result is already expanded inline — only drill further when necessary.

## Topic Keys (upsert semantics)

- Use `sv_mem_suggest_topic_key(category, what)` to generate a stable `category/kebab-case` key.
- Pass `topic_key` to `sv_mem_save` to update in place instead of creating duplicates.
- **Convention:** kebab-case in English. Examples: `standard/design-system`, `architecture/component-card`, `decision/use-bun-instead-of-npm`, `bugfix/tab-transition-absolute-position`.

## When to save what

| Situation | Category | topic_key example |
| :--- | :--- | :--- |
| Visual style / design system / Tailwind tokens | `standard` | standard/design-system |
| Reusable component or UI pattern | `architecture` | architecture/component-card |
| Workflow / methodology / build process | `standard` | standard/workflow-dev-process |
| User workflow preference / collaboration style (per project) | `standard` | standard/user-workflow-... |
| Architectural decision (and rationale) | `decision` | decision/... |
| Code convention / naming / folder structure | `standard` | standard/code-conventions |
| Complex or non-obvious bug fixed | `bugfix` | bugfix/... |
| Future feature idea / deferred improvement | `idea` | idea/... |
| Relevant Q&A with lasting value | `qa` | qa/... |
| Rejected library or framework feature | `decision` | decision/avoid-... |
| Session progress checkpoint | `journal` | journal/... |

**Golden rule:** when you define, change, or reuse a style, component, methodology, or convention, save it as `standard` or `architecture` with a topic_key — not just as a journal. Use `sv_mem_capture_passive` for lightweight observations that don't need an explicit save decision.
- **Autonomous User Workflow Learning (per project):** When the user states or corrects how they prefer to work in this project (e.g., phase-by-phase execution, test/lint validation before commits, language preferences), save it as `category="standard"` with `topic_key="standard/user-workflow-..."` and `pinned="true"`.
- **Idea Lifecycle:** Save future ideas with `category="idea"`. Active ideas surface in the Auto-Boot Bundle; mark completed or discarded ideas by prefixing `what` with `RESUELTO:` via `sv_mem_update`.

## Instructions

> **Tool names in Antigravity:** sv-memory MCP tools are namespaced per client — match by their `sv_*` suffix (e.g. `sv_graph_explore`, `sv_mem_search`, `sv_spec_list`). Always call the tool whose name ends with the referenced `sv_*` name.

### Before reading source files

1. **ONE call to understand code:** Call `sv_graph_explore(path="file,symbol1,symbol2")` — resolves multiple symbols in one call, returns each symbol's structural role, surgical line-numbered source snippets, the call path between them, blast radius, and linked memories. This replaces manual `god_nodes` + `explain` + `query` + `path` chaining.
2. **If you don't know the exact name:** Call `sv_graph_search(query="keyword")` to discover matching nodes across id/label/path. Then explore the results with `sv_graph_explore` or `sv_graph_explain`.
3. Call `sv_mem_search` with keywords related to the task to check if a past decision, discussion, or bug fix already exists.
4. Only read the raw source file after the graph and memory context has been exhausted.

### When fixing bugs

1. Use `sv_mem_search` with category `bugfix` to check if this bug was previously diagnosed.
2. Use `sv_graph_query` on the affected module to see what depends on it and what it imports.
3. After fixing, save a memory with category `bugfix` via `sv_mem_save`, using `sv_mem_suggest_topic_key` to get a stable key.

### When making architectural decisions

1. Use `sv_mem_search` with category `decision` or `architecture`.
2. Use `sv_graph_explain` on key modules to understand their centrality.
3. Save the decision with category `architecture` or `decision` and a topic_key.

### Before proposing or changing behavior (Spec-Driven Decision Cycle)

If the change touches behavior, contracts, APIs, or architecture, use this loop. Config/docs-only changes are exempt.

1. **List pending:** `sv_spec_list()` shows active changes with status and task progress.
2. **Context + Propose:** `sv_graph_explore(path=..., include_changes="true")` for context, then `sv_propose_spec(slug=..., title=..., what=..., where_path=..., requirements=..., tasks=..., capability_path=...)` with pre-flight check (BLOCK/WARN/PASS). The `requirements` carries OpenSpec-style deltas (ADDED/MODIFIED/REMOVED/RENAMED, RFC 2119, GIVEN/WHEN/THEN scenarios).
3. **Get + Apply:** `sv_spec_list(change_id="<slug>")` retrieves proposal/design/tasks. Implement code, then `sv_update_spec(change_id=..., tasks=...)` marks completed checkboxes.
4. **Validate:** `sv_validate_decision(change_id=...)` re-checks after edits (PASS/WARN/BLOCK); validate delta requirements (RFC 2119 presence, MODIFIED scenario drops).
5. **Commit:** `sv_commit_spec(change_id=...)` promotes to durable decision memory, merges deltas into capability state, stamps applied.

### Before asking the user to commit (Architectural Self-Review)

1. Call `sv_graph_diff(base_ref="HEAD")` to inspect structural changes (added symbols, dependencies, blast radius). Note: the graph auto-syncs whenever `sv_graph_explore` runs.

### Periodic maintenance

1. Call `sv_mem_review` to list stale, duplicate, or consolidation-candidate memories.
2. Call `sv_mem_conflicts action=scan` to detect potential duplicates; judge them with `sv_mem_judge` (supersedes / conflicts_with / relates_to).
3. Call `sv_mem_compact` after many topic-key upserts to keep search fast.
4. Call `sv_mem_stats` for a cheap overview of memory distribution.

## Tool Quick Reference

- **Graph:** `sv_graph_explore` (ONE-call explore: multi-symbol + source + call path + linked memories + active changes), `sv_graph_search` (discover nodes by pattern when name is unknown), `sv_graph_communities` (list top communities), `sv_graph_diff`, `sv_graph_query`, `sv_graph_explain`, `sv_graph_god_nodes`, `sv_graph_path`
- **Spec Flow:** `sv_spec_list` (with optional `change_id`), `sv_propose_spec`, `sv_update_spec`, `sv_validate_decision`, `sv_commit_spec` (list → inspect → propose → update → validate → commit cycle)
- **Spec Mirror (CLI):** `sv-memory specs export | import <slug> | list | archive | capabilities` (human-readable Markdown projection of changes and capability state under `.sv-memory/specs/` and `openspec/`)
- **Session:** `sv_mem_session_start`, `sv_mem_session_summary`, `sv_mem_session_end`, `sv_mem_context`
- **Memory CRUD:** `sv_mem_save`, `sv_mem_update`, `sv_mem_get`, `sv_mem_delete`, `sv_mem_search`, `sv_mem_timeline`
- **Pin / Priority:** `sv_mem_pin` (action='unpin' to clear)
- **Knowledge quality:** `sv_mem_suggest_topic_key`, `sv_mem_judge`, `sv_mem_compact`, `sv_mem_review`, `sv_mem_capture_passive`, `sv_mem_conflicts`, `sv_mem_stats`
- **User intent:** `sv_mem_capture_prompt` (record what the user asked, recoverable via `sv_mem_context`)
- **Maintenance/admin (opt-in):** `sv_mem_diagnose`, `sv_mem_compare`, `sv_mem_merge_projects`, `sv_graph_report`, `sv_graph_viz`, `sv_graph_merge`, `sv_graph_surprising_connections` — registered only when `SV_MEMORY_FULL_TOOLS=1`
