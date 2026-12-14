# Agent Setup

Connect sv-memory to your AI coding assistant using two clearly separated commands:

1. **`sv-memory configure`** *(once per machine)* — registers the MCP server globally (`~/.config/opencode/opencode.json` / `.jsonc`, Antigravity `mcp_config.json`, `claude mcp add`, `~/.codex/config.toml`, Zed) and grants global MCP tool permissions (`~/.claude/settings.json`, `~/.gemini/antigravity-cli/settings.json`).
2. **`sv-memory init`** *(per project)* — initializes the repository (SQLite registration, code graph, `.sv-memory/conventions.md`, `AGENTS.md`, Git hook) and wires project-local agent files without touching global `$HOME` configs (warns if global MCP is missing).

## Supported agents

| Agent          | Project Wiring Command          | What gets installed (global via `configure` + project via `init`)                   |
| :------------- | :------------------------------ | :---------------------------------------------------------------------------------- |
| Claude Code    | `sv-memory init --agent claude-code` | Global: `claude mcp add` + `~/.claude/settings.json` allow-list (`configure`). Project: `PreToolUse` + lifecycle hooks, `AGENTS.md` (`.mcp.json` fallback if `claude` CLI is absent). |
| OpenCode       | `sv-memory init --agent opencode`    | Global: `opencode.json` / `opencode.jsonc` MCP + `instructions` (`configure`). Project: `SKILL.md`, `.sv-memory/conventions.md`, `AGENTS.md`. |
| Cursor         | `sv-memory init --agent cursor`      | `.cursor/mcp.json` MCP config, `.cursorrules` protocol injection |
| Antigravity CLI | `sv-memory init --agent antigravity` | Global: `mcp_config.json` + allow-list (`configure`). Project: native skill, `PreToolUse` + `PreInvocation` hooks, rule, `AGENTS.md`. |
| Codex          | `sv-memory init --agent codex`       | Global: `~/.codex/config.toml` (`configure`). Project: `.codex/config.toml`, `AGENTS.md`, native MCP `instructions`. |
| Pi             | `sv-memory init --agent pi`          | `.pi/mcp.json` MCP config, `AGENTS.md` protocol (Pi reads AGENTS.md natively) |
| Git            | `sv-memory hooks install --platform git` | `.git/hooks/post-commit` hook for automated passive commit capture |

## Quick start

```bash
# 1. Once per machine: register global MCP server + permissions
sv-memory configure

# 2. Per project: initialize repository + wire project agents
cd /path/to/your-project
sv-memory init                # interactive project initialization (prompts for agents, installs Git post-commit hook)
sv-memory init --agent antigravity # initialize and wire a single agent directly
sv-memory init --agents claude-code,cursor # initialize and wire specific agents
sv-memory init --all          # initialize and wire all agents without prompt
sv-memory init --status       # show per-agent and git install status (read-only)
sv-memory hooks status        # show PreToolUse hooks, skills, and MCP statuses
```

`sv-memory init --status` is read-only: it prints the installation status of
every supported agent and Git. `sv-memory init` is idempotent — re-running it refreshes the
project config without duplicating entries or touching global `$HOME` configs. After installing,
**restart your assistant** so it reloads the MCP config and hooks.

### Init Flags

- `--agent <name>`: configure only the specified agent during init (e.g. `antigravity`, `claude-code`).
- `--agents <a,b,c>`: comma-separated list of agents to configure during init.
- `--all`: configure all supported assistants without interactive prompt.
- `--status`: show per-agent and git installation status in this project (read-only).
- `--skip-setup`: initialize database, rules, and git hook, skipping assistant wiring.
- `--soft`: opt out of the default graph-first (strict) mode and use nudge-only mode instead (`--strict` is accepted for backward compatibility but redundant since graph-first is now the default on all platforms).

## Updating sv-memory (post-update)

`sv-memory update` replaces the binary atomically. To refresh global permissions/MCP configs and update project skills, hooks, and protocol rules:

```bash
sv-memory update                # 1. replace the binary
sv-memory configure             # 2. refresh global MCP + newly added tool permissions
cd /path/to/your-project
sv-memory init                  # 3. auto-reconciles project skills, hooks, conventions.md, and AGENTS.md
```

Why steps 2 & 3 are recommended:
- `sv-memory configure` re-scans the current tool set and **grants any newly added MCP tools** to the global static allow-lists (`~/.claude/settings.json`, `~/.gemini/antigravity-cli/settings.json`) idempotently.
- `sv-memory init` **re-injects the protocol** (`AGENTS.md` / `.cursorrules`), projects `.sv-memory/conventions.md`, and refreshes skills (`.agents/skills/sv-memory/SKILL.md`, OpenCode `SKILL.md`), ensuring agent instructions match the latest binary features.
- Both commands are **idempotent and non-destructive** — they preserve existing user settings and refuse to overwrite malformed JSON files.

Then restart your assistant so it reloads the MCP config and new tools. Verify with `sv-memory version` and `sv-memory init --status` (read-only status table).

## Remembering project conventions

sv-memory makes recorded conventions binding, not just searchable:

- **Save conventions as `standard`** (and pin the critical ones with `sv_mem_pin`).
  The Auto-Boot Context Bundle renders Pinned memories and the Standards &
  Conventions section **with their rule** (`learned`, falling back to `why`) and
  marks them authoritative, so agents apply them without you restating them.
  `sv_mem_save` also nudges you toward `category="standard"` when a journal reads
  like a convention.
- **Lazy auto-boot fallback (`autoboot_mode`).** On clients without a lifecycle
  hook (OpenCode, Codex, Cursor, Pi), if the model skips `sv_mem_session_start`,
  the MCP server still prepends project conventions on the first tool call:
  - `conventions` (default) — a compact digest of pinned memories + top standards
    with their rules (bounded: pinned 5, standards 3, each truncated to
    `bundle_why_chars`).
  - `banner` — only the one-line notice (maximum token economy).
  - `full` — the complete Auto-Boot Context Bundle.

  Set it per project or globally, e.g. `sv-memory configure set autoboot_mode banner`.

## Per-agent details

> **Session fallback on every client:** hooks are the preferred way to start a
> session with the full Auto-Boot Context Bundle, but they are not required.
> If no hook started a session, the MCP server lazily creates one on the first
> non-session tool call, prepends a one-time `[sv-memory Auto-Boot]` banner, and
> adopts that row when the agent later calls `sv_mem_session_start` (persisting
> its explicit `goal`/`directory`).

### Claude Code

- **MCP config:** if the `claude` CLI is on your PATH, run the printed
  `claude mcp add sv-memory ...` command to register the server at user scope. Otherwise a
  project-local `.mcp.json` is written and Claude Code picks it up automatically.
- **Hooks:** `sv-memory init --agent claude-code` installs six hook scripts under
  `.claude/hooks/` and registers them in `.claude/settings.json`:
  - `PreToolUse` (matcher `Read|Glob|Grep`) — nudges the agent to query memory/graph before
    reading files. With the opt-in silent context injection
    (`sv-memory hooks install --platform claude-code --context-injection`) the first `Read`
    of each file also injects a compact graph+memory context pack as `additionalContext`.
  - `UserPromptSubmit` — **deterministic**: persists every user prompt via
    `sv-memory capture prompt` (model-agnostic prompt capture).
  - `SessionStart` — **deterministic**: auto-starts the sv-memory session (when none is
    active) and injects the Auto-Boot Context Bundle as `additionalContext`, so any model
    receives prior context without needing to call `sv_mem_session_start`.
  - `SessionEnd` — **deterministic**: auto-closes the session with `sv-memory session end`
    (idempotent, preserves a saved summary), so no active session leaks.
  - `PreCompact` — fires right before context compaction and tells the agent to save a
    session summary first (context recovery).
  - `SubagentStop` — reminds the agent to persist durable findings from subagents.
- **Permissions:** the 42 sv-memory tools are added to the `~/.claude/settings.json`
  allow-list (`mcp__sv-memory__<tool>`) so the agent calls them without prompting.

### OpenCode

- **MCP config:** written to `~/.config/opencode/opencode.json` (merged, existing servers
  preserved).
- **Skill:** `SKILL.md` installed under `.opencode/skills/sv-memory/` so the agent can load
  the sv-memory workflow with the `skill` tool. Carries the full workflow: session lifecycle,
  graph-first exploration, spec cycle, topic keys, when-to-save table, and periodic maintenance.
- **MCP instructions & Turn-0 conventions (native):** OpenCode (V1 and V2) injects the
  MCP server's compact `instructions` field (≤ 480 chars) into the system prompt
  automatically. In addition, `sv-memory init` projects pinned memories and top
  standards into `.sv-memory/conventions.md`, and `sv-memory configure` registers it in
  `opencode.json` / `opencode.jsonc` `instructions` so Turn-0 conventions are loaded before any tool call. No TypeScript plugin
  is installed.
- **Protocol:** sv-memory rules are injected into `AGENTS.md`.
- **Curated tool surface (`tool_profile`):** the MCP server defines **42 tools total** and
  defaults to `tool_profile: core` (**15 essential workflow tools**) to minimize per-turn
  schema token overhead. Set `tool_profile` to `standard` (34 tools) or `full` (42 tools),
  or set `SV_MEMORY_FULL_TOOLS=1` in the server environment to expose every tool.
- **Init-gated dormant mode (`require_init`, default `true`):** even when MCP is configured globally, `sv-memory mcp` stays dormant (**0 tools**, zero DB writes) outside directories initialized with `sv-memory init` (and never activates on `$HOME`, temp roots, or `~/.config/**`). Use `--project <dir>` or `SV_MEMORY_PROJECT_DIR` if a client spawns from `$HOME`, or `SV_MEMORY_REQUIRE_INIT=0` to restore legacy behavior.

### Cursor

- **MCP config:** `.cursor/mcp.json` is written at the project root (merged). Cursor reads
  it automatically.
- **Protocol:** sv-memory rules are injected into `.cursorrules`.

### Antigravity CLI (agy)

- **MCP config:** written to the Antigravity `mcp_config.json` (merged).
- **Skill:** native skill installed under `.agents/skills/sv-memory/SKILL.md` with YAML
  frontmatter. Carries the full workflow (session, graph-first, spec cycle, topic keys,
  maintenance), identical to OpenCode except the session note (Antigravity auto-starts
  the session via its `PreInvocation` hook).
- **Hooks:** `.agents/hooks.json` invoking native Go CLI subcommands:
  `sv-memory hooks agy-pretool` (PreToolUse, matching `read_file|view_file|grep_search|list_dir`)
  and `sv-memory hooks agy-preinvocation` (PreInvocation). The `PreInvocation` hook
  deterministically starts the session and injects the Auto-Boot Context Bundle (or
  `ConventionsDigest` if a prior session is still active) via `systemMessage` on the first
  invocation of a conversation, then injects a compact adaptive reminder (active spec
  changes) on later invocations — so any Gemini model uses sv-memory without a manual
  `sv_mem_session_start`. Soft mode always allows the read; `--strict` blocks the first raw
  file read of each conversation with a JSON `deny` + graph-first reason. Strict is
  fail-open: it never deadlocks when sv-memory is missing or `SV_MEMORY_STRICT_DISABLE=1` is set.
- **Rule:** a short always-on rule at `.agents/rules/sv-memory.md` (`trigger: always_on`)
  keeps the graph-first/spec-first protocol salient for models that dilute the large
  injected `AGENTS.md`.
- **Permissions:** the 42 sv-memory tools are added to the Antigravity settings allow-list
  (`mcp(sv-memory/<tool>)`).

### Codex

- **MCP config:** the `[mcp_servers.sv-memory]` block is written into the project-local
  `.codex/config.toml` (or created). Codex reads it for trusted projects.
- **Native instructions:** Codex reads the MCP server's `instructions` field and injects it
  as server-wide guidance, and the sv-memory protocol is injected into `AGENTS.md` — no hook
  is required.

### Pi

- **MCP config:** `.pi/mcp.json` is written at the project root (merged). Pi reads it for
  project-scoped servers once the project is trusted.
- **Protocol:** sv-memory rules are injected into `AGENTS.md`, which Pi reads natively at
  startup (global and project scope).

## Surviving compaction

The sv-memory protocol (injected into `AGENTS.md` / `.cursorrules`)
instructs the agent, after a context compaction or reset, to:

1. call `sv_mem_session_summary` with the compacted summary content,
2. call `sv_mem_context` to recover the last session state,
3. only then continue working.

This recovery flow is what makes sv-memory survive context compaction — the system-prompt
protocol block (not a hook) guarantees the agent remembers to restore context even when the
working window is lost.

## Status & teardown

```bash
sv-memory init --status          # per-agent install status
sv-memory hooks status          # hook + context-injection status
sv-memory hooks uninstall       # remove hooks/skills/plugins
sv-memory permissions revoke    # remove the MCP tool allow-list
```

See [spect.md](spect.md) and the [README](../README.md) for the full CLI and MCP tool
reference.
