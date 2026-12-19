package hook

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestClaudeLifecycleHooksNoopWithoutMarker(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("bash hook scripts are POSIX-only")
	}
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash not available")
	}

	uninitDir := t.TempDir()
	scripts := []string{
		"scripts/claude-code-session-start.sh",
		"scripts/claude-code-session-end.sh",
		"scripts/claude-code-user-prompt-submit.sh",
		"scripts/claude-code-precompact.sh",
		"scripts/claude-code-subagent-stop.sh",
		"scripts/claude-code-strict.sh",
		"scripts/claude-code-soft.sh",
	}

	for _, name := range scripts {
		content, err := hookScriptsFS.ReadFile(name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		scriptPath := filepath.Join(t.TempDir(), filepath.Base(name))
		if err := os.WriteFile(scriptPath, content, 0755); err != nil {
			t.Fatal(err)
		}

		cmd := exec.Command("bash", scriptPath)
		cmd.Dir = uninitDir
		cmd.Env = append(os.Environ(), "CLAUDE_PROJECT_DIR="+uninitDir, "PROMPT=hello", "CLAUDE_TOOL_CALL_NAME=Read")
		var outBuf, errBuf bytes.Buffer
		cmd.Stdout = &outBuf
		cmd.Stderr = &errBuf

		if err := cmd.Run(); err != nil {
			t.Fatalf("%s exited with error in uninitialized dir: %v (stderr=%s)", name, err, errBuf.String())
		}
		if outBuf.Len() != 0 || errBuf.Len() != 0 {
			t.Fatalf("%s must emit no output when uninitialized, got stdout=%q stderr=%q", name, outBuf.String(), errBuf.String())
		}
	}
}
