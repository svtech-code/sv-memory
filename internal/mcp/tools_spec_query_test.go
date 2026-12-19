package mcp

import (
	"context"
	"strings"
	"testing"

	mcpgo "github.com/mark3labs/mcp-go/mcp"
	"github.com/svtech-code/sv-memory/internal/memory"
)

func TestUpdateSpecHandler(t *testing.T) {
	tempDir, pool, cfg := setupTestEnv(t)
	defer cleanupTestEnv(tempDir, pool)

	server := NewServer(pool, cfg)
	propose := server.GetTool("sv_propose_spec")
	update := server.GetTool("sv_update_spec")
	if propose == nil || update == nil {
		t.Fatal("sv_propose_spec or sv_update_spec tool not registered")
	}

	ctx := context.Background()

	// 1. Propose change
	propReq := mcpgo.CallToolRequest{}
	propReq.Params.Name = "sv_propose_spec"
	propReq.Params.Arguments = map[string]any{
		"slug":  "add-oauth-flow",
		"title": "Add OAuth Flow",
		"what":  "Implement OAuth2 login",
		"tasks": "- [ ] 1. Setup client\n- [ ] 2. Add callback handler",
	}
	res, err := propose.Handler(ctx, propReq)
	if err != nil || res.IsError {
		t.Fatalf("propose failed: err=%v, res=%v", err, res)
	}

	// 2. Update tasks (mark task 1 completed) by slug
	updReq := mcpgo.CallToolRequest{}
	updReq.Params.Name = "sv_update_spec"
	updReq.Params.Arguments = map[string]any{
		"change_id": "add-oauth-flow",
		"tasks":     "- [x] 1. Setup client\n- [ ] 2. Add callback handler",
		"design":    "Use standard oauth2 library with PKCE",
	}
	updRes, err := update.Handler(ctx, updReq)
	if err != nil || updRes.IsError {
		t.Fatalf("update failed: err=%v, res=%v", err, updRes)
	}
	text := textContent(updRes.Content[0])
	if !strings.Contains(text, "Change updated") {
		t.Errorf("expected 'Change updated' in response, got: %s", text)
	}
	if !strings.Contains(text, "1/2 (50%)") {
		t.Errorf("expected task progress summary '1/2 (50%%)', got: %s", text)
	}

	// Verify database state
	c, err := memory.GetChangeBySlug(pool.Reader, cfg.ProjectID, "add-oauth-flow")
	if err != nil || c == nil {
		t.Fatalf("failed to retrieve updated change: %v", err)
	}
	if c.Design != "Use standard oauth2 library with PKCE" {
		t.Errorf("expected updated design, got: %q", c.Design)
	}
	if !strings.Contains(c.Tasks, "- [x] 1. Setup client") {
		t.Errorf("expected updated tasks in DB, got: %q", c.Tasks)
	}
}

func TestSpecListHandler(t *testing.T) {
	tempDir, pool, cfg := setupTestEnv(t)
	defer cleanupTestEnv(tempDir, pool)

	server := NewServer(pool, cfg)
	tool := server.GetTool("sv_spec_list")
	if tool == nil {
		t.Fatal("sv_spec_list tool not registered")
	}

	ctx := context.Background()

	// Empty state
	req := mcpgo.CallToolRequest{}
	req.Params.Name = "sv_spec_list"
	res, err := tool.Handler(ctx, req)
	if err != nil {
		t.Fatalf("sv_spec_list failed: %v", err)
	}
	text := textContent(res.Content[0])
	if !strings.Contains(text, "No active changes") {
		t.Errorf("expected 'No active changes', got: %s", text)
	}

	// Create a change with tasks
	propReq := mcpgo.CallToolRequest{}
	propReq.Params.Name = "sv_propose_spec"
	propReq.Params.Arguments = map[string]any{
		"slug":  "test-list",
		"title": "Test List Feature",
		"what":  "Verify sv_spec_list returns changes with task progress",
		"tasks": "- [x] 1. Done\n- [ ] 2. Pending",
	}
	_, propErr := server.GetTool("sv_propose_spec").Handler(ctx, propReq)
	if propErr != nil {
		t.Fatalf("propose failed: %v", propErr)
	}

	// List should now show the change
	res, err = tool.Handler(ctx, req)
	if err != nil {
		t.Fatalf("sv_spec_list failed: %v", err)
	}
	text = textContent(res.Content[0])
	if !strings.Contains(text, "test-list") {
		t.Errorf("expected slug in list, got: %s", text)
	}
	if !strings.Contains(text, "1/2") {
		t.Errorf("expected task progress 1/2, got: %s", text)
	}

	// Create 7 applied changes to verify the default cap (max 5 applied shown when status is omitted)
	for i := 1; i <= 7; i++ {
		slug := "applied-change-" + string(rune('0'+i))
		c, cErr := memory.CreateChange(pool.Writer, cfg.ProjectID, slug, "Applied Title", "what", "", "", "", "")
		if cErr != nil {
			t.Fatalf("CreateChange %s failed: %v", slug, cErr)
		}
		if _, cErr = memory.UpdateChangeStatus(pool.Writer, cfg.ProjectID, c.ID, memory.ChangeStatusApplied); cErr != nil {
			t.Fatalf("UpdateChangeStatus %s failed: %v", slug, cErr)
		}
	}

	res, err = tool.Handler(ctx, req)
	if err != nil {
		t.Fatalf("sv_spec_list with applied cap failed: %v", err)
	}
	text = textContent(res.Content[0])
	if !strings.Contains(text, "+2 older applied changes omitted") {
		t.Errorf("expected omission notice for +2 older applied changes, got:\n%s", text)
	}

	// Explicit status="applied" must list all 7 applied changes
	reqApplied := mcpgo.CallToolRequest{}
	reqApplied.Params.Name = "sv_spec_list"
	reqApplied.Params.Arguments = map[string]any{"status": "applied"}
	resApplied, err := tool.Handler(ctx, reqApplied)
	if err != nil {
		t.Fatalf("sv_spec_list(status=applied) failed: %v", err)
	}
	textApplied := textContent(resApplied.Content[0])
	if !strings.Contains(textApplied, "Active spec changes (7)") {
		t.Errorf("expected all 7 applied changes when status='applied', got:\n%s", textApplied)
	}
}

func TestSpecListDetailInCoreProfile(t *testing.T) {
	tempDir, pool, cfg := setupTestEnv(t)
	defer cleanupTestEnv(tempDir, pool)
	cfg.Settings.ToolProfile = "core"

	server := NewServer(pool, cfg)
	if server.GetTool("sv_spec_get") != nil {
		t.Fatal("expected sv_spec_get to be omitted in core profile")
	}
	tool := server.GetTool("sv_spec_list")
	if tool == nil {
		t.Fatal("sv_spec_list tool not registered")
	}

	ctx := context.Background()
	propReq := mcpgo.CallToolRequest{}
	propReq.Params.Name = "sv_propose_spec"
	propReq.Params.Arguments = map[string]any{
		"slug":   "core-detail-change",
		"title":  "Core Detail Change",
		"what":   "Verify sv_spec_list(change_id) inspects change in core profile",
		"design": "Unified list/detail handler",
		"tasks":  "- [ ] 1. Task A",
	}
	if _, err := server.GetTool("sv_propose_spec").Handler(ctx, propReq); err != nil {
		t.Fatalf("propose failed: %v", err)
	}

	req := mcpgo.CallToolRequest{}
	req.Params.Name = "sv_spec_list"
	req.Params.Arguments = map[string]any{"change_id": "core-detail-change"}
	res, err := tool.Handler(ctx, req)
	if err != nil || res.IsError {
		t.Fatalf("sv_spec_list(change_id) failed: err=%v, res=%v", err, res)
	}
	text := textContent(res.Content[0])
	for _, want := range []string{"core-detail-change", "Verify sv_spec_list(change_id) inspects change in core profile", "Unified list/detail handler", "0/1"} {
		if !strings.Contains(text, want) {
			t.Errorf("expected %q in detail output, got:\n%s", want, text)
		}
	}
}

func TestSpecGetHandler(t *testing.T) {
	tempDir, pool, cfg := setupTestEnv(t)
	defer cleanupTestEnv(tempDir, pool)

	server := NewServer(pool, cfg)
	tool := server.GetTool("sv_spec_get")
	if tool == nil {
		t.Fatal("sv_spec_get tool not registered")
	}

	ctx := context.Background()

	// Create a change with full content
	propReq := mcpgo.CallToolRequest{}
	propReq.Params.Name = "sv_propose_spec"
	propReq.Params.Arguments = map[string]any{
		"slug":         "get-test-change",
		"title":        "Get Test Change",
		"what":         "Verify sv_spec_get returns full change record",
		"goal":         "Ensure completeness",
		"where_path":   "internal/test/",
		"tasks":        "- [ ] 1. First task\n- [ ] 2. Second task",
		"design":       "Simple test design",
		"requirements": "## ADDED Requirements\n\n### Requirement: Test\nThe system SHALL verify spec_get works.\n\n#### Scenario: Get change\n- WHEN sv_spec_get is called\n- THEN full record is returned\n",
	}
	_, propErr := server.GetTool("sv_propose_spec").Handler(ctx, propReq)
	if propErr != nil {
		t.Fatalf("propose failed: %v", propErr)
	}

	// Get by slug
	req := mcpgo.CallToolRequest{}
	req.Params.Name = "sv_spec_get"
	req.Params.Arguments = map[string]any{"change_id": "get-test-change"}
	res, err := tool.Handler(ctx, req)
	if err != nil {
		t.Fatalf("sv_spec_get failed: %v", err)
	}
	text := textContent(res.Content[0])

	if !strings.Contains(text, "get-test-change") {
		t.Errorf("expected slug in response, got: %s", text)
	}
	if !strings.Contains(text, "Verify sv_spec_get returns full change record") {
		t.Errorf("expected 'what' (proposal) in response, got: %s", text)
	}
	if !strings.Contains(text, "Ensure completeness") {
		t.Errorf("expected goal in response, got: %s", text)
	}
	if !strings.Contains(text, "Simple test design") {
		t.Errorf("expected design in response, got: %s", text)
	}
	if !strings.Contains(text, "0/2") {
		t.Errorf("expected task progress 0/2, got: %s", text)
	}
	if !strings.Contains(text, "ADDED Requirements") {
		t.Errorf("expected delta requirements in response, got: %s", text)
	}
	if !strings.Contains(text, "The system SHALL verify spec_get works") {
		t.Errorf("expected requirement body in response, got: %s", text)
	}

	// Not found
	req.Params.Arguments = map[string]any{"change_id": "nonexistent"}
	res, err = tool.Handler(ctx, req)
	if err != nil {
		t.Fatalf("sv_spec_get failed: %v", err)
	}
	if !res.IsError {
		t.Error("expected error for nonexistent change")
	}
}

func TestActivePlanAnchorLifecycleInMCPResponses(t *testing.T) {
	tempDir, pool, cfg := setupTestEnv(t)
	defer cleanupTestEnv(tempDir, pool)

	server := NewServer(pool, cfg)
	ctx := context.Background()

	// Seed a memory so sv_mem_search returns via s.respond
	saveReq := mcpgo.CallToolRequest{}
	saveReq.Params.Name = "sv_mem_save"
	saveReq.Params.Arguments = map[string]any{
		"category": "decision",
		"what":     "Anchor test decision",
		"why":      "Verify anchor appears",
		"learned":  "Stay on task",
	}
	if _, err := server.GetTool("sv_mem_save").Handler(ctx, saveReq); err != nil {
		t.Fatalf("sv_mem_save failed: %v", err)
	}

	// 1. Propose spec with 2 pending tasks
	propReq := mcpgo.CallToolRequest{}
	propReq.Params.Name = "sv_propose_spec"
	propReq.Params.Arguments = map[string]any{
		"slug":  "anchor-flow",
		"title": "Anchor Flow",
		"tasks": "- [ ] 1. First step\n- [ ] 2. Second step",
	}
	if _, err := server.GetTool("sv_propose_spec").Handler(ctx, propReq); err != nil {
		t.Fatalf("sv_propose_spec failed: %v", err)
	}

	searchReq := mcpgo.CallToolRequest{}
	searchReq.Params.Name = "sv_mem_search"
	searchReq.Params.Arguments = map[string]any{"query": "Anchor"}
	res1, err := server.GetTool("sv_mem_search").Handler(ctx, searchReq)
	if err != nil || res1.IsError {
		t.Fatalf("sv_mem_search #1 failed: %v", err)
	}
	text1 := textContent(res1.Content[0])
	if !strings.Contains(text1, "[Active plan: `anchor-flow` (0/2) | next: 1. First step]") {
		t.Errorf("expected initial active plan anchor, got:\n%s", text1)
	}

	// 2. Update first task completed -> anchor advances to second task
	updReq := mcpgo.CallToolRequest{}
	updReq.Params.Name = "sv_update_spec"
	updReq.Params.Arguments = map[string]any{
		"change_id": "anchor-flow",
		"tasks":     "- [x] 1. First step\n- [ ] 2. Second step",
	}
	if _, updErr := server.GetTool("sv_update_spec").Handler(ctx, updReq); updErr != nil {
		t.Fatalf("sv_update_spec failed: %v", updErr)
	}

	res2, err := server.GetTool("sv_mem_search").Handler(ctx, searchReq)
	if err != nil || res2.IsError {
		t.Fatalf("sv_mem_search #2 failed: %v", err)
	}
	text2 := textContent(res2.Content[0])
	if !strings.Contains(text2, "[Active plan: `anchor-flow` (1/2) | next: 2. Second step]") {
		t.Errorf("expected updated active plan anchor, got:\n%s", text2)
	}

	// 3. Commit spec -> anchor clears
	ch, chErr := memory.GetChangeBySlug(pool.Reader, cfg.ProjectID, "anchor-flow")
	if chErr != nil || ch == nil {
		t.Fatalf("GetChangeBySlug failed: %v", chErr)
	}
	commitReq := mcpgo.CallToolRequest{}
	commitReq.Params.Name = "sv_commit_spec"
	commitReq.Params.Arguments = map[string]any{"change_id": ch.ID}
	if _, commitErr := server.GetTool("sv_commit_spec").Handler(ctx, commitReq); commitErr != nil {
		t.Fatalf("sv_commit_spec failed: %v", commitErr)
	}

	res3, err := server.GetTool("sv_mem_search").Handler(ctx, searchReq)
	if err != nil || res3.IsError {
		t.Fatalf("sv_mem_search #3 failed: %v", err)
	}
	text3 := textContent(res3.Content[0])
	if strings.Contains(text3, "[Active plan:") {
		t.Errorf("expected active plan anchor to clear after commit, got:\n%s", text3)
	}
}
