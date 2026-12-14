<p align="center">
  <img src="assets/logo.png" width="180" alt="sv-memory logo">
</p>

<h1 align="center">Persistent Memory & Code Graph for AI Agents</h1>

<p align="center">
  <b>Eliminate context amnesia for AI coding agents with persistent decision memories, FTS5 BM25 search, and sub-millisecond structural code graphs.</b>
</p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue.svg" alt="License"></a>
  <a href="https://golang.org/"><img src="https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go" alt="Go Version"></a>
  <a href="https://github.com/svtech-code/sv-memory/actions/workflows/ci.yml"><img src="https://github.com/svtech-code/sv-memory/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://goreportcard.com/report/github.com/svtech-code/sv-memory"><img src="https://goreportcard.com/badge/github.com/svtech-code/sv-memory" alt="Go Report Card"></a>
  <a href="https://modelcontextprotocol.io/"><img src="https://img.shields.io/badge/MCP-Protocol%20v1.0-purple.svg" alt="MCP Protocol"></a>
  <a href="https://sqlite.org/"><img src="https://img.shields.io/badge/Storage-SQLite%20WAL%20%2B%20FTS5-003B57?logo=sqlite" alt="SQLite WAL"></a>
  <a href="README_ES.md"><img src="https://img.shields.io/badge/Lang-Espa%C3%B1ol-orange.svg" alt="Spanish Version"></a>
</p>

<p align="center">
  <a href="#-key-features">Key Features</a> •
  <a href="#-architecture">Architecture</a> •
  <a href="#-getting-started">Getting Started</a> •
  <a href="#-cli-commands-reference">CLI Commands</a> •
  <a href="#-model-context-protocol-mcp-tools">MCP Tools</a> •
  <a href="documentation/getting_started_guide.md">Guide (EN)</a> •
  <a href="documentation/CODEBASE-GUIDE.md">Codebase (EN)</a> •
  <a href="documentation/getting_started_guide_ES.md">Guía (ES)</a>
</p>

---

## 📖 Quick Links

> 💡 **New to sv-memory?** Check out the step-by-step [Getting Started & Installation Guide](documentation/getting_started_guide.md) ([Español](documentation/getting_started_guide_ES.md)), the [Codebase Guide](documentation/CODEBASE-GUIDE.md) for a tour of the key data flows, or read the [Español README](README_ES.md).

---

## 🚀 Key Features

| Category             | Feature                    | Description                                                                                                                           |
| :------------------- | :------------------------- | :------------------------------------------------------------------------------------------------------------------------------------ |
| 🧠 **Memory**        | **FTS5 BM25 & Scoping**    | SQLite Full-Text Search with BM25 relevance ranking and path-scoped directory filtering.                                              |
| ⚖️ **Governance**    | **Spec-Driven Decisions**  | Native propose → validate → commit cycle: `sv_propose_spec`/`sv_validate_decision`/`sv_commit_spec` pre-flight proposals against rules and invariants before code is written, with OpenSpec-style delta requirements (ADDED/MODIFIED/REMOVED/RENAMED + RFC 2119 + scenarios) merged into a durable per-capability state. |
| ⚡ **Autonomy**      | **Auto-Boot Context**      | `sv_mem_session_start` delivers previous session summaries, key decisions, and top graph hubs in 1 tool call; the MCP server also lazily starts and adopts sessions on clients without a hook. |
| 🧹 **Maintenance**   | **Auto-Compaction Worker** | `sv_mem_compact` consolidates historical topic key revisions to keep storage ultra-lean.                                              |
| 🕸️ **Graph**         | **Sub-ms LRU Cache**       | Parses 17 languages, Leiden communities, god nodes & bridge nodes with `<1ms` mtime-validated RAM cache.                              |
| 🔍 **Diagnostics**   | **Graph Health Gate**      | `DiagnoseGraph` detects dangling edges, orphan nodes, and unlinked Markdown/SQL AST entities.                                         |
| 🎨 **Interfaces**    | **Interactive TUI**        | Terminal User Interface (`sv-memory tui`) for memory inspection, search, and graph diagnostics.                                       |
| 📦 **Export**        | **Obsidian & Cypher**      | Exports to linked Markdown Obsidian Vaults (`[[wikilinks]]`) and Neo4j / FalkorDB Cypher scripts.                                     |
| 🔄 **Collaboration** | **Git Sync Chunks**        | Git sync via `.sv-memory/chunks/{id}.json` files per memory conflict-free for distinct IDs; same-ID edits surface resolvable markers. |
| 🛡️ **Integration**   | **PreToolUse Hooks**       | Intercepts raw file reads in Claude Code and Antigravity CLI (agy) to query memory first.                                  |

---

## 🛠️ Architecture

```mermaid
flowchart TD
    subgraph Clients["AI Clients & Assistants"]
        A1[Cursor / VS Code]
        A2[Claude Code / Antigravity CLI / OpenCode / Codex / Pi]
    end

    subgraph Core["sv-memory Single-Binary Core"]
        MCP[MCP Server JSON-RPC]
        TUI[Terminal UI 'sv-memory tui']

        subgraph Engines["Engines"]
            ME[Memory Engine FTS5 BM25]
            GE[Graph Engine Leiden + Tree-Sitter]
            GC[In-Memory LRU Cache <1ms]
        end
    end

    subgraph Storage["Persistence & Storage"]
        DB[(SQLite WAL DB ~/.config/sv-memory/storage.db)]
        GIT[Repository Chunks .sv-memory/chunks/*.json]
        OBS[Obsidian Vault & Cypher Exports]
    end

    Clients <-->|Stdio MCP Protocol| MCP
    MCP <--> ME
    MCP <--> GC
    GC <--> GE
    ME <--> DB
    GE <--> DB
    TUI <--> DB
    DB <-->|Git Sync| GIT
    DB -->|Export| OBS
```

---

## 📦 Getting Started

### 1. Installation

**Prebuilt binary (recommended)** a single self-contained binary for macOS, Linux, and Windows:

```bash
# macOS / Linux
curl -fsSL https://raw.githubusercontent.com/svtech-code/sv-memory/main/install.sh | bash

# Windows (PowerShell)
iwr -useb https://raw.githubusercontent.com/svtech-code/sv-memory/main/install.ps1 | iex
```

> The installer verifies the downloaded binary against the release's SHA-256
> `checksums.txt` a mismatched hash aborts the installation.

> On macOS/Linux the binary is installed to `$HOME/.local/bin` (no `sudo` needed).
> On Windows it is installed to `%LOCALAPPDATA%\sv-memory` and added to your user PATH.

**Update to the latest version:**

```bash
sv-memory update
```

This checks GitHub Releases, downloads the binary for your platform, verifies its
SHA-256 checksum, and replaces the running executable. Your memories and configuration
are stored separately and are never affected by an update.

> **After updating, re-wire your agents.** The update only replaces the binary — it does
> not refresh your MCP allow-lists or injected protocol. Run `sv-memory init` (or
> `setup <agent>` per agent) so newly added MCP tools are granted and the protocol/skill
> text matches the new binary, then restart your assistant. See
> [AGENT-SETUP.md](documentation/AGENT-SETUP.md#updating-sv-memory-post-update).

**From source** (pure Go, no CGO required):

```bash
git clone https://github.com/svtech-code/sv-memory.git
cd sv-memory
go build -o sv-memory ./cmd/sv-memory
mv sv-memory ~/.local/bin/
```

> **Note (macOS Apple Silicon):** Always use `mv` rather than `cp` when installing the binary. Overwriting an existing binary in place triggers a macOS kernel SIGKILL with "Code Signature Invalid" ([golang/go#63997](https://github.com/golang/go/issues/63997)).

### 2. Interactive Setup (`sv-memory configure`)

Configure editors and CLI clients (MCP servers), then grant MCP tool permissions in Phase 4:

```bash
sv-memory configure
```

### 3. Initialize Repository (`sv-memory init`)

Run inside any project directory to register SQLite DB, scan code graph, and inject protocol rules (`AGENTS.md`):

```bash
cd /path/to/your-project
sv-memory init
```

### 4. Install PreToolUse Hooks (`sv-memory hooks install`)

Run inside the project root so agents query memory before reading files:

```bash
cd /path/to/your-project
sv-memory hooks install --platform antigravity
# strict mode: deny the first raw file read to force a memory search first
sv-memory hooks install --platform antigravity --strict
# silent context injection (Claude Code): first Read of each file injects a
# compact graph+memory context pack as additionalContext (opt-in, default off)
sv-memory hooks install --platform claude-code --context-injection
```

**Hook modes and degradation:** Claude Code uses lightweight shell nudges that never call the MCP server, while Antigravity CLI uses native Go handlers (`sv-memory hooks agy-pretool` and `sv-memory hooks agy-preinvocation`). **Soft** mode never blocks and always allows the read; **strict** returns a JSON `deny` on the _first_ file read of each conversation so the agent must consult `sv_mem_search`/`sv_graph_query` first. Blocking is only implemented where the platform supports it (Antigravity CLI matches `read_file|view_file|grep_search|list_dir` and returns `{"decision":"deny","reason":...}`); on Claude Code, strict mode is nudge-only and never blocks. Antigravity CLI's native Go `PreInvocation` hook deterministically auto-starts the session and injects the Auto-Boot Context Bundle (or `ConventionsDigest` if a prior session is active) via `systemMessage` on the first invocation, then an adaptive nudge on later invocations. Independently of hooks, the MCP server itself lazily starts a session on the first non-session tool call (or adopts an orphaned active session > 5 min) and prepends a one-time `[sv-memory Auto-Boot]` header (`autoboot_mode=conventions` default with cached `ConventionsDigest`; `banner` for notice-only, `full` for the whole bundle), then adopts that session if the agent later calls `sv_mem_session_start`. Strict is **fail-open**: if sv-memory is not initialized (no `.sv-memory/`), the binary is missing, or `SV_MEMORY_STRICT_DISABLE=1` is set, the hook allows the read instead of deadlocking the agent.

**Silent context injection (`--context-injection`, opt-in):** with Claude Code hooks, the first `Read` of each file injects `sv-memory context <file>` output — the node's graph role plus linked memories (title + truncated `why`, bounded to 3) — as `additionalContext`. Output is cached per file for the session and time-bounded (2s portable timeout); the hook always exits 0, so a missing binary or `.sv-memory` never breaks a tool call. Disable with `sv-memory hooks uninstall --context-injection`. `additionalContext` injection is Claude Code-only: Antigravity keeps its native Go `PreInvocation` hook and OpenCode projects `.sv-memory/conventions.md` (wired into `opencode.json` `instructions`) alongside `SKILL.md`, while Codex, Pi, and Cursor rely on compact MCP `instructions` + `AGENTS.md`. By default, the MCP server exposes `tool_profile: core` (**15 essential tools** out of 42; set `standard` or `full` / `SV_MEMORY_FULL_TOOLS=1` for all).

### 5. Restart the Agent & Verify

Restart your AI assistant, then confirm everything is wired up:

```bash
sv-memory permissions status --platform antigravity   # Granted: 42 / 42
sv-memory hooks status                                # antigravity: ✅ installed
sv-memory diagnose
```

### 6. Interactive Terminal Exploration (`sv-memory tui`)

Browse memories, run BM25 search, check graph health diagnostics, and export notes:

```bash
sv-memory tui
```

---

## 💻 CLI Commands Reference

| Command                            | Category        | Description                                                                              |
| :--------------------------------- | :-------------- | :--------------------------------------------------------------------------------------- |
| `sv-memory init`                   | **Project**     | Initializes repository, scans dependency graph, projects `.sv-memory/conventions.md`, injects `AGENTS.md`, and wires project agents (`--agent`, `--agents`, `--all`, `--status`). See [AGENT-SETUP.md](documentation/AGENT-SETUP.md). |
| `sv-memory version`                | **Info**        | Prints the current version, commit hash, and Go runtime.                                 |
| `sv-memory update`                 | **Maintenance** | Checks for new releases, verifies the binary checksum (SHA-256), and auto-updates.       |
| `sv-memory mcp`                    | **Server**      | Launches Model Context Protocol server over stdio (`--project <dir>` / `SV_MEMORY_PROJECT_DIR`). Stays dormant (0 tools, zero DB writes) outside directories initialized with `sv-memory init` (`require_init: true`). |
| `sv-memory tui`                    | **Interface**   | Launches interactive terminal user interface for memories and graph diagnostics.         |
| `sv-memory configure`              | **Setup**       | Global (once per machine) wizard to register MCP servers and tool permissions for OpenCode, Antigravity (agy), Claude Code, Codex, Zed, etc. |
| `sv-memory configure get/set/list` | **Setup**       | Reads/writes YAML config values globally (`~/.config/sv-memory/config.yaml`) or project-locally (`--local`). |
| `sv-memory sync`                   | **Git Sync**    | Manual bidirectional sync between SQLite DB and `.sv-memory/chunks/*.json`.              |
| `sv-memory specs export/import/list/archive/capabilities` | **Spec Mirror** | Manages the human-readable Markdown projection of spec changes and capability state under `.sv-memory/specs/` (auto-written by sync; import reconciles human edits back into the authoritative store; capabilities lists the current requirement state). |
| `sv-memory diagnose`               | **Diagnostics** | Verifies DB connections, schema integrity, write permissions, and paths.                 |
| `sv-memory stats`                  | **Analytics**   | Displays project memory counts, 24h saves, active sessions, and relations.               |
| `sv-memory export [file]`          | **Export**      | Exports all non-deleted memories of the project to a portable JSON file.                 |
| `sv-memory import <file>`          | **Import**      | Imports memories from a JSON file using upsert by ID.                                    |
| `sv-memory delete session <id>`    | **Maintenance** | Deletes an empty session (fails if it contains memories).                                |
| `sv-memory delete project <id>`    | **Maintenance** | Cascade-deletes a project's data (`--hard` removes it permanently).                      |
| `sv-memory projects list`          | **Project**     | Lists all registered projects with memory/session counts.                                |
| `sv-memory projects prune`         | **Project**     | Removes empty projects from the central registry.                                        |
| `sv-memory projects consolidate`   | **Project**     | Merges a source project's data into a target project, then prunes the source.            |
| `sv-memory graph rebuild`          | **Graph**       | Forces full rescan of codebase files and updates structural graph tables.                |
| `sv-memory graph path <src> <tgt>` | **Graph**       | Finds shortest dependency path between two code nodes (up to 10 hops).                   |
| `sv-memory graph explain <node>`   | **Graph**       | Displays fan-in/fan-out, centrality, and metadata for a symbol or file.                  |
| `sv-memory graph communities`      | **Graph**       | Detects Leiden community clusters, god nodes, and bridge nodes.                          |
| `sv-memory graph wiki`             | **Export**      | Generates Markdown wiki pages per Leiden community.                                      |
| `sv-memory graph viz`              | **Export**      | Generates interactive HTML visualization (`vis.js`).                                     |
| `sv-memory graph merge <a> <b>`    | **Graph**       | Union-merges two project graphs into a JSON snapshot.                                    |
| `sv-memory obsidian-export`        | **Export**      | Exports memories into linked Obsidian Markdown notes (`[[wikilinks]]`).                  |
| `sv-memory conflicts`              | **Memory**      | Detects semantic overlap and memory conflicts across the project.                        |
| `sv-memory capture`                | **Memory**      | Passively captures git commits or journal observations into persistent memory.           |
| `sv-memory capture prompt "<text>"` | **Memory**     | Captures the user's prompt as a local observation attached to the active session (CLI parity with `sv_mem_capture_prompt`, for hooks/plugins). |
| `sv-memory session start`          | **Session**     | Starts a coding session and prints the Auto-Boot context bundle (CLI parity with `sv_mem_session_start`, for hooks/plugins). |
| `sv-memory session summary <id>`   | **Session**     | Saves a structured summary (goal/discoveries/accomplished/next-steps/files) for a session. |
| `sv-memory session end`            | **Session**     | Ends the active session (or `--session-id`) with an optional summary, mirroring `sv_mem_session_end`. |
| `sv-memory session active`         | **Session**     | Prints the active session ID or `none`.                                                 |
| `sv-memory hooks install`          | **Hooks**       | Installs PreToolUse and Git post-commit hooks for Claude Code, Antigravity, and Git. |
| `sv-memory permissions list`       | **Permissions** | Lists all sv-memory MCP tools with descriptions.                                         |
| `sv-memory permissions status`     | **Permissions** | Shows granted/missing MCP permissions per platform.                                      |
| `sv-memory permissions grant`      | **Permissions** | Writes MCP tool allow-lists (`--all`/`--tool`, `--dry-run`) for Antigravity/Claude Code. |
| `sv-memory permissions revoke`     | **Permissions** | Removes sv-memory allow-list entries, preserving unrelated permissions.                  |

---

## 🧩 Model Context Protocol (MCP) Tools

### 🧠 Memory Tools

- **`sv_mem_save`**: Persists architectural decisions, bugfixes, or standards with auto Git sync, and links the memory to its code node in the dependency graph when a `where_path` is provided.
- **`sv_mem_update`**: Partially updates an existing memory by ID (keeps identity, advances revision).
- **`sv_mem_search`**: FTS5 search with **BM25 ranking**, category/path filters, and **match_mode** (`all` / `any`). `graph_boost` (default on) expands a `path` search to the whole graph community, annotating community rows with `[graph]`.
- **`sv_mem_get`**: Retrieves full content of a specific memory with optional truncation.
- **`sv_mem_timeline`**: Chronological context around a memory (Layer 2 progressive disclosure).
- **`sv_mem_suggest_topic_key`**: Generates stable `category/kebab-case` topic key for upsert.
- **`sv_mem_judge`**: Creates relations between memories (`supersedes`, `conflicts_with`, `relates_to`).
- **`sv_mem_compare`**: Side-by-side comparison of two memories.
- **`sv_mem_review`**: Lists stale, duplicate, or consolidation candidates; `action="mark_reviewed"` resets a memory's policy-review deadline.
- **`sv_mem_stats`**: Aggregate memory statistics and per-category breakdowns, plus the current active project (ID, name, path) and the **session token ledger** (estimated tokens injected since `sv_mem_session_start` vs the `max_response_tokens` budget).
- **`sv_mem_diagnose`**: Runs read-only health checks (database, FTS5, project, and graph integrity).
- **`sv_mem_delete`**: Soft-deletes (or hard-deletes) a memory.
- **`sv_mem_pin`**: Pins a local memory so it surfaces first in session context; `action="unpin"` clears it.
- **`sv_mem_fetch_reference`**: Fetches an external URL and returns clean markdown. Ideal for reading API docs or GitHub issues to formulate decisions.
- **`sv_mem_capture_passive`**: Logs lightweight journal entries automatically.
- **`sv_mem_capture_prompt`**: Records what the user asked (Engram `mem_save_prompt` parity) so future sessions have context about user goals; recoverable via `sv_mem_context` and counted by `sv_mem_stats`. Local-only (not git-synced).
- **`sv_mem_merge_projects`**: Merges project variants into a canonical project (admin) — moves all memories, sessions, relations, and graph data from `from` into `to`, then deletes the source. Mirrors `sv-memory projects consolidate`.
- **`sv_mem_conflicts`**: Surfaces memory conflicts with semantic overlap analysis; `action=scan semantic=true` LLM-judges candidate pairs via the agent CLI (claude/opencode).
- **`sv_mem_compact`**: Consolidates historical topic key revisions into unified summary records with health checks and auto-compaction.

### ⚖️ Decision Engine Tools (Spec-Driven / OpenSpec)

- **`sv_propose_spec`**: Registers a spec change (proposal) and runs a pre-flight check against rules/invariants — a pinned overlapping rule returns **BLOCK**, an ordinary overlap **WARN**, otherwise **PASS**. Zero LLM cost by default. Accepts OpenSpec-style delta `requirements` (ADDED/MODIFIED/REMOVED/RENAMED, RFC 2119, GIVEN/WHEN/THEN scenarios) targeting a single `capability_path`.
- **`sv_update_spec`**: Updates an active spec change proposal during implementation: updates task checklist progress (`- [x]`), refines technical design, proposal rationale, goal, affected path, capability path, or delta requirements with automatic mirror sync.
- **`sv_validate_decision`**: Re-checks a proposal after edits (PASS/WARN/BLOCK) and validates its delta requirements against the current capability state (RFC 2119 presence, MODIFIED scenario drops); `semantic='true'` opts into a batched agent re-ranking (fails open to the deterministic verdict).
- **`sv_commit_spec`**: Promotes a validated change into a durable `decision`/`standard` memory (topic_key `decision/<slug>`), wires the rationale edge, records `conflicts_with` relations, merges the delta requirements into the capability state (`.sv-memory/specs/capabilities/` + graph spec nodes), and stamps it applied. A BLOCK or a requirements merge conflict rejects the commit unless `force='true'` overrides it.

### ⏱️ Session Tools

- **`sv_mem_session_start`**: Registers a coding session and delivers the **Auto-Boot Context Bundle**. It also adopts a session lazily started by the server, persisting the explicit `goal`/`directory` on the same row.
- **`sv_mem_session_end`**: Closes active session with summary.
- **`sv_mem_session_summary`**: Updates session goal, discoveries, accomplished, and next steps.
- **`sv_mem_context`**: Recovers context from the last completed session.

### 🕸️ Graph Tools

- **`sv_graph_explore`**: Unified explore for code understanding in one bounded call: pass one or more comma-separated symbols/paths to get structural roles, surgical line-numbered source snippets, shortest call path between them, blast radius, linked memories, and active spec changes (with automatic incremental graph refresh).
- **`sv_graph_diff`**: Compares structural code elements (symbols, calls, imports, blast radius impact) between a Git base reference and the working tree.
- **`sv_graph_query`**: BFS dependency query with sub-millisecond LRU cache. Returns Mermaid diagram.
- **`sv_graph_path`**: Shortest dependency path between two nodes.
- **`sv_graph_explain`**: Detailed node information with fan-in/fan-out metrics and actionable refactor suggestions.
- **`sv_graph_god_nodes`**: Identifies highly-connected hub nodes.
- **`sv_graph_surprising_connections`**: Finds unexpected or non-obvious dependencies with bridge-score highlights.
- **`sv_graph_communities`**: Lists top Leiden communities or details specific community members.
- **`sv_graph_search`**: Discovers graph nodes matching text patterns across ID, label, and file paths.
- **`sv_graph_report`**: Generates a comprehensive architectural summary digest (`GRAPH_REPORT.md`).
- **`sv_graph_viz`**: Generates interactive HTML visualization (`vis.js`).
- **`sv_graph_merge`**: Union-merges two project graphs by node ID into a JSON snapshot.

---

## ⚙️ AI Client Configuration Examples

### Cursor / Claude Desktop

Add the following snippet to your client's MCP configuration JSON:

```json
{
  "mcpServers": {
    "sv-memory": {
      "command": "~/.local/bin/sv-memory",
      "args": ["mcp"]
    }
  }
}
```

> Use the full path to your installed binary: `~/.local/bin/sv-memory` on macOS/Linux,
> or `%LOCALAPPDATA%\sv-memory\sv-memory.exe` on Windows.

### Granting MCP Tool Permissions

Some agents (Antigravity CLI, Claude Code) use a static allow-list and prompt for
approval on every unlisted MCP tool call. `sv-memory` can manage that allow-list
for you, either from the `configure` wizard (Phase 4) or standalone:

```bash
# Show the 42 tools with descriptions
sv-memory permissions list

# Grant all 42 tools to Antigravity CLI (dry-run first to preview)
sv-memory permissions grant --platform antigravity --all --dry-run
sv-memory permissions grant --platform antigravity --all

# Grant a subset
sv-memory permissions grant --platform claude-code --tool sv_mem_search,sv_mem_get

# Inspect state, then revoke if needed
sv-memory permissions status
sv-memory permissions revoke --platform antigravity
```

- **Antigravity** writes `mcp(sv-memory/<tool>)` entries into `~/.gemini/antigravity-cli/settings.json`.
- **Claude Code** writes `mcp__sv-memory__<tool>` entries into `~/.claude/settings.json`.
- **OpenCode** allows MCP tools by default (no allow-list) and **Codex** approves interactively — both are skipped.
- Unrelated entries (e.g. `command(npm run)`) are always preserved.
- Restart your AI assistant after granting to load the new permissions.

In the `sv-memory configure` wizard, **Phase 4** lists the 42 tools for you to choose
which to authorize (press `a` to select all and `x` to select none) on the configured
platforms.

---

## 🔄 Public vs Private Repositories & Git Sync Workflow

`sv-memory` adapts how `.sv-memory/` is handled in Git depending on whether your repository is **Public / Local-only** (default) or a **Private Team Repository** (opt-in):

| Mode | Setting | `.gitignore` Behavior (Automatic) | What is Committed to Git? | Best For |
| :--- | :--- | :--- | :--- | :--- |
| **🔒 Public / Local-Only (Default)** | `git_sync_enabled: false` | Automatically adds `.sv-memory/` to `.gitignore` | **Nothing** in `.sv-memory/`. All memories, graph nodes, and spec mirrors stay 100% local on your machine. | Open-source / public repos, personal projects, or solo workflows where internal notes must not be published. |
| **🤝 Private Team Git Sync (Opt-in)** | `git_sync_enabled: true` | Removes blanket `.sv-memory/` from `.gitignore`; ignores only `.sv-memory/context-injection-enabled` | `.sv-memory/config.json`, `.sv-memory/chunks/*.json` (memories), and `.sv-memory/specs/` (OpenSpec changes & capabilities). | Private company/team repos where developers and AI agents share architectural decisions and specs across clones. |

### 1. Public or Local-Only Repositories (Default)

When you run `sv-memory init` without `--git-sync`, `git_sync_enabled` defaults to `false` and `sv-memory` automatically ensures `.sv-memory/` is listed in your `.gitignore`.

```bash
# Initialize in local-only / public-safe mode (default)
sv-memory init
```

> ⚠️ **Why never commit `.sv-memory/` in a public repository?**
> Memories (`decision`, `journal`, `bugfix`, `qa`) and spec proposals contain internal architectural reasoning and debugging history that become world-readable once pushed. `sv-memory init` and `sv-memory configure` detect public GitHub remotes via `gh` and warn you automatically.

**If you previously committed `.sv-memory/` by accident and want to switch to Public / Local-only mode without losing your local memories:**

```bash
# 1. Disable Git sync for this project (automatically adds .sv-memory/ back to .gitignore)
sv-memory configure set git_sync_enabled false --local

# 2. Untrack .sv-memory/ from Git index while keeping your local files on disk
git rm -r --cached .sv-memory
git add .gitignore
git commit -m "chore(memory): keep .sv-memory local-only"
```

### 2. Private Team Repositories (Sharing Memory & Specs via Git)

In a **private** repository, enabling Git sync lets every teammate and AI agent inherit the team's architectural decisions, standards, bugfixes, and OpenSpec capabilities automatically.

```bash
# Option A: Enable directly during project initialization
sv-memory init --git-sync

# Option B: Enable on an already-initialized project
sv-memory configure set git_sync_enabled true --local
```

**How to commit and sync in a Private Team repo:**

1. **When saving decisions or specs:** As you work, `sv_mem_save` and `sv_commit_spec` automatically write per-memory chunks to `.sv-memory/chunks/{id}.json` and spec mirrors to `.sv-memory/specs/`.
2. **When committing your work:** Include `.sv-memory/` in your commit (or as a dedicated commit):
   ```bash
   git add .sv-memory/ .gitignore
   git commit -m "chore(memory): sync architectural decisions and specs"
   ```
3. **After `git pull` / `git merge`:** Starting the MCP server (`sv-memory mcp`), running `sv-memory init`, or running `sv-memory sync` automatically imports any new or updated team chunks into your local SQLite database.

### 3. Handling Merge Conflicts in `.sv-memory/chunks/`

The manual `sv-memory sync` command is an explicit user action and always runs, even
when auto-sync is disabled. Because each memory lives in its own `.sv-memory/chunks/{id}.json` file, teammates or agents editing **different** memories never conflict.

**Same-memory edits are _not_ zero-conflict.** When two clones edit the _same_ memory
ID (typically via topic-key upserts), Git produces conflict markers inside `{id}.json`:

```json
<<<<<<< HEAD
{ "id": "abc123", "what": "my local change" }
=======
{ "id": "abc123", "what": "their change" }
>>>>>>> remote
```

What happens on `sv-memory sync` / auto-import:

- A chunk with unresolved conflict markers (or any unparseable JSON) is **skipped with
  a warning**; the rest of the chunks still import. It does **not** abort the whole sync.
- When a pulled chunk would overwrite a local version that is **newer** (higher
  `revision_count`) or **diverged at the same revision**, a last-writer-wins warning is
  logged — the git chunk wins, but the lost local edit is surfaced instead of silently
  dropped.

To resolve a conflicted chunk: edit `{id}.json` to the desired content (removing the
`<<<<<<<`/`=======`/`>>>>>>>` markers), `git add` it, and re-run `sv-memory sync`.

---

## 🔐 Secret Hygiene

sv-memory is designed not to persist credentials, API keys, or `.env` contents.

- **Secret redaction:** every memory text field is scanned by `SanitizeText` (OpenAI `sk-…`,
  Anthropic `sk-ant-…`, Google `AIzaSy…`, JWTs, PEM/private keys, DB connection strings, and
  generic `password=…`/`token=…` assignments) **before** being written to SQLite on the
  normal save path, on imports (`sv-memory import`, git chunk sync), and on session summaries.
  The redaction is re-applied on read and on every export so sanitized values stay sanitized.
- **Graph:** `.env`, `*.pem`, `*.key`, `id_rsa`, and `credentials` files are never indexed
  (not in the scanned extensions), and the default `.sv-memoryignore` also excludes them plus
  `.ssh/`, `.aws/`, `.gcp/`, and `secrets.yaml`. Content-derived graph text (markdown
  headings, `TODO:`/`WHY:` comments, SQL defaults) is redacted before persistence.
- **Storage:** the SQLite database lives outside the repo (`~/.config/sv-memory/storage.db` by
  default) and `.gitignore` covers `*.db`/`*.sqlite`; only the per-memory chunk JSON (already
  redacted) is committed to Git for team sharing.
- **Defense in depth:** because the graph indexes `.md`/`.sql` files (which can embed secrets),
  keep `SECRETS.md` and similar files out of the graph by adding them to `.sv-memoryignore`.
- **Local tools:** the MCP server speaks stdio only (no network), project IDs are hashed, and
  all SQL is parameterized; no shell is ever invoked with interpolated user input.

---

## 📄 License

Developed under the **SVTech** ecosystem. Released under the [MIT License](LICENSE).
