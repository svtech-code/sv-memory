package protocol

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInjectProtocol_CreateNew(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "protocol-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	injected, err := InjectProtocol(tempDir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(injected) != 1 || injected[0] != "AGENTS.md" {
		t.Errorf("expected [AGENTS.md], got: %v", injected)
	}

	content, err := os.ReadFile(filepath.Join(tempDir, "AGENTS.md"))
	if err != nil {
		t.Fatalf("failed to read created AGENTS.md: %v", err)
	}

	if !strings.Contains(string(content), "<!-- SV-MEMORY:START -->") {
		t.Error("created AGENTS.md does not contain the start comment tag")
	}
}

func TestInjectProtocol_UpdateExisting(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "protocol-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Create a pre-existing target file
	targetFile := filepath.Join(tempDir, ".cursorrules")
	initialContent := "## User Custom Rules\n"
	err = os.WriteFile(targetFile, []byte(initialContent), 0644)
	if err != nil {
		t.Fatalf("failed to write initial file: %v", err)
	}

	injected, err := InjectProtocol(tempDir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// It should inject into .cursorrules, and NOT create AGENTS.md since foundAny = true
	if len(injected) != 1 || injected[0] != ".cursorrules" {
		t.Errorf("expected [.cursorrules], got: %v", injected)
	}

	content, err := os.ReadFile(targetFile)
	if err != nil {
		t.Fatalf("failed to read updated file: %v", err)
	}

	if !strings.HasPrefix(string(content), "## User Custom Rules\n") {
		t.Error("original content was corrupted or removed")
	}

	if !strings.Contains(string(content), "<!-- SV-MEMORY:START -->") {
		t.Error("updated file does not contain the injected protocol block")
	}

	// Verify idempotency: calling it again should result in no changes
	injected2, err := InjectProtocol(tempDir)
	if err != nil {
		t.Fatalf("unexpected error on second run: %v", err)
	}
	if len(injected2) != 0 {
		t.Errorf("expected no changes on second run, got: %v", injected2)
	}
}

// TestProtocolTemplateContainsSpecDriven guards the injected template against
// drifting out of sync with the Spec-Driven Decision Engine: if the template
// ever loses the decision-cycle section or its tools, a future sv-memory init /
// setup <agent> would inject a protocol that omits sv_propose_spec /
// sv_validate_decision / sv_commit_spec from the agent's operating rules.
func TestProtocolTemplateContainsSpecDriven(t *testing.T) {
	required := []string{
		"## Spec-Driven Decision Cycle (MANDATORY before behavior/architecture changes):",
		"sv_spec_list",
		"sv_spec_list(change_id=\"<slug>\")",
		"sv_propose_spec",
		"sv_validate_decision",
		"sv_commit_spec",
		"sv_graph_explore(path=\"<file>\", include_changes=\"true\")",
		"**Spec Flow:**",
		"**Spec Mirror (CLI):**",
		"sv-memory specs export",
		"'draft' → 'proposed' → 'validated' → 'applied' (→ 'archived') | 'rejected'",
	}
	for _, s := range required {
		if !strings.Contains(protocolTemplate, s) {
			t.Errorf("protocolTemplate is missing the spec-driven marker %q — re-sync the injected template", s)
		}
	}
}

// TestProtocolTemplateTeachesToolNameResolution guards the injected template
// against losing the tool-name resolution rule: each MCP client prefixes
// sv-memory tool names with a server namespace, and weaker models (deepseek)
// fail to map the canonical sv_* names to the prefixed tools, so the template
// must teach suffix matching with concrete per-client examples.
func TestProtocolTemplateTeachesToolNameResolution(t *testing.T) {
	required := []string{
		"Tool-name resolution",
		"sv-memory_sv_graph_explore",
		"mcp__sv-memory__sv_graph_explore",
		"YOU MUST ALWAYS call 'sv_mem_session_start' FIRST",
		"Hook-managed on Claude Code / Antigravity",
	}
	for _, s := range required {
		if !strings.Contains(protocolTemplate, s) {
			t.Errorf("protocolTemplate is missing the marker %q", s)
		}
	}
	if strings.Contains(protocolTemplate, "Auto-managed on OpenCode") {
		t.Error("protocolTemplate must not claim sessions are auto-managed on OpenCode")
	}
}

// TestProtocolTemplateLeadsWithWorkflowCard guards the model-agnostic TL;DR
// card: it must be the first thing after the title (before the detailed
// CRITICAL_INSTRUCTIONS) so a weak model that dilutes the long protocol still
// reads the ordered, non-negotiable workflow.
func TestProtocolTemplateLeadsWithWorkflowCard(t *testing.T) {
	card := "## TL;DR — the non-negotiable workflow (any model, any client)"
	cardIdx := strings.Index(protocolTemplate, card)
	if cardIdx < 0 {
		t.Fatalf("protocolTemplate is missing the TL;DR workflow card")
	}
	if critIdx := strings.Index(protocolTemplate, "<CRITICAL_INSTRUCTIONS>"); critIdx >= 0 && cardIdx > critIdx {
		t.Errorf("TL;DR card must appear before <CRITICAL_INSTRUCTIONS>")
	}
	for _, marker := range []string{
		"Before any code",
		"binding project rules",
		"never ask the user to restate them",
		"run the Spec Cycle",
		"ask clarifying questions BEFORE coding",
		"stay on task",
	} {
		if !strings.Contains(protocolTemplate, marker) {
			t.Errorf("workflow card is missing marker %q", marker)
		}
	}
}

// TestProtocolTemplateEnforcesAuthoritativeConventions guards the rule that
// makes sv-memory actually apply recorded project conventions instead of
// waiting for the user to restate them — the core fix for "it forgets our
// conventions".
func TestProtocolTemplateEnforcesAuthoritativeConventions(t *testing.T) {
	required := []string{
		"**Authoritative conventions:**",
		"authoritative project rules",
		"MUST NOT ask the user to restate a convention",
	}
	for _, s := range required {
		if !strings.Contains(protocolTemplate, s) {
			t.Errorf("protocolTemplate is missing the authoritative-conventions marker %q", s)
		}
	}
}

// TestProtocolTemplateGuidesGraphFirst guards the injected template against
// losing the graph-exploration guidance: the graph is the agent's substitute
// for grep/read on indexed code, so the template must lead with explore-first
// (read-equivalent) wording and keep the concrete anti-patterns that prevent
// agents from redundantly re-fetching source the graph already returned.
func TestProtocolTemplateGuidesGraphFirst(t *testing.T) {
	required := []string{
		"## Graph — use it instead of grep/read on synced code:",
		"'sv_graph_explore' BEFORE reading or grepping",
		"treat it as already read",
		"### Anti-patterns (don't):",
		"Don't re-verify graph results with grep",
		"Don't grep or read first",
		"Don't hand-reconstruct a flow",
		"sv_graph_explore, sv_graph_search",
		"sv_graph_report",
	}
	for _, s := range required {
		if !strings.Contains(protocolTemplate, s) {
			t.Errorf("protocolTemplate is missing the graph-first marker %q — re-sync the injected template", s)
		}
	}
}
