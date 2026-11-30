#!/bin/bash
# sv-memory PreToolUse hook -- Antigravity CLI (agy) strict mode
#
# Delegates to the native Go CLI handler (`sv-memory hooks agy-pretool --strict`).
# Fail-open: emits allow when sv-memory is unavailable.
command -v sv-memory >/dev/null 2>&1 || { echo '{"decision":"allow"}'; exit 0; }
sv-memory hooks agy-pretool --strict 2>/dev/null || echo '{"decision":"allow"}'
exit 0
