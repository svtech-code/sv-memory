#!/bin/bash
# sv-memory SessionStart hook — Claude Code
# Delegates to the native Go CLI handler (`sv-memory hooks claude-session-start`)
# for deterministic init-gated auto-boot without python3. Fail-open: always exits 0.
[ -n "${CLAUDE_PROJECT_DIR:-}" ] && cd "$CLAUDE_PROJECT_DIR" 2>/dev/null
[ -d ".sv-memory" ] || exit 0
SV=sv-memory
command -v "$SV" >/dev/null 2>&1 || exit 0

# Portable hash of PWD: must match the hash used by claude-code-strict.sh
# for the temp flag files.
sv_mem_hash() {
  { md5sum 2>/dev/null || md5 -q 2>/dev/null || shasum -a 256 2>/dev/null; } | cut -d' ' -f1
}

# Clear per-session strict/read/write flags so the graph-first redirect and
# write nudge fire again in this new session.
SESSION_KEY=$(echo "$PWD" | sv_mem_hash)
if [ -n "$SESSION_KEY" ]; then
  rm -f "/tmp/.sv-memory-strict-${SESSION_KEY}" "/tmp/.sv-memory-write-${SESSION_KEY}" 2>/dev/null
fi

"$SV" hooks claude-session-start 2>/dev/null || true
exit 0
