#!/bin/bash
# sv-memory PreInvocation hook -- Antigravity CLI (agy)
#
# Delegates to the native Go CLI handler (`sv-memory hooks agy-preinvocation`)
# for low-latency execution. Fail-open: prints `{}` and exits 0.
command -v sv-memory >/dev/null 2>&1 || { echo '{}'; exit 0; }
sv-memory hooks agy-preinvocation 2>/dev/null || echo '{}'
exit 0
