package db

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestInitDBCreatesPrivateFile(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "sv-mem-db-perms")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	dbPath := filepath.Join(tempDir, "private_storage.db")
	database, err := InitDB(dbPath)
	if err != nil {
		t.Fatalf("failed to initialize database: %v", err)
	}
	defer database.Close()

	info, err := os.Stat(dbPath)
	if err != nil {
		t.Fatalf("failed to stat database file: %v", err)
	}

	// Windows has no POSIX permission bits: os.Stat().Mode().Perm() always
	// reports 0666 for a normal (non-read-only) file and os.Chmod only toggles
	// the read-only attribute (the 0200 writable bit). The owner-only 0600
	// restriction is only meaningful and verifiable on unix-like systems, so
	// the permission assertion is skipped there.
	if runtime.GOOS == "windows" {
		return
	}
	if perm := info.Mode().Perm(); perm != 0600 {
		t.Errorf("expected database file mode 0600, got %#o", perm)
	}
}

func TestInitDBAndRegisterProject(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "sv-mem-db-test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	dbPath := filepath.Join(tempDir, "test_storage.db")

	// 1. Test database initialization
	database, err := InitDB(dbPath)
	if err != nil {
		t.Fatalf("failed to initialize test database: %v", err)
	}
	defer database.Close()

	// Verify tables are created
	rows, err := database.Query("SELECT name FROM sqlite_master WHERE type='table'")
	if err != nil {
		t.Fatalf("failed to query sqlite_master: %v", err)
	}
	defer rows.Close()

	tables := make(map[string]bool)
	for rows.Next() {
		var name string
		if scanErr := rows.Scan(&name); scanErr == nil {
			tables[name] = true
		}
	}

	requiredTables := []string{"projects", "memories", "graph_nodes", "graph_edges"}
	for _, table := range requiredTables {
		if !tables[table] {
			t.Errorf("expected table %s to exist in SQLite database", table)
		}
	}

	// 2. Test RegisterProject
	projectID := "test-project-123"
	projectName := "test-project"
	projectPath := "/tmp/test-project"

	err = RegisterProject(database, projectID, projectName, projectPath)
	if err != nil {
		t.Fatalf("failed to register project: %v", err)
	}

	// Verify details
	var count int
	err = database.QueryRow("SELECT COUNT(*) FROM projects WHERE id = ?", projectID).Scan(&count)
	if err != nil {
		t.Fatalf("failed to query registered project count: %v", err)
	}

	if count != 1 {
		t.Errorf("expected project count to be 1, got %d", count)
	}

	var registeredPath string
	err = database.QueryRow("SELECT path FROM projects WHERE id = ?", projectID).Scan(&registeredPath)
	if err != nil {
		t.Fatalf("failed to query registered project path: %v", err)
	}

	if registeredPath != projectPath {
		t.Errorf("expected path to be %s, got %s", projectPath, registeredPath)
	}
}

func TestMigrateLegacyGraphSchema(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "sv-mem-legacy-graph-schema")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	dbPath := filepath.Join(tempDir, "test_storage.db")
	database, err := InitDB(dbPath)
	if err != nil {
		t.Fatalf("failed to init db: %v", err)
	}
	defer database.Close()

	// Simulate a legacy DB whose graph tables use a single-column PK.
	if _, err = database.Exec("DROP TABLE IF EXISTS graph_edges"); err != nil {
		t.Fatalf("drop edges: %v", err)
	}
	if _, err = database.Exec("DROP TABLE IF EXISTS graph_nodes"); err != nil {
		t.Fatalf("drop nodes: %v", err)
	}
	if _, err = database.Exec(`CREATE TABLE graph_nodes (
		id TEXT PRIMARY KEY,
		project_id TEXT NOT NULL,
		node_type TEXT NOT NULL,
		label TEXT NOT NULL,
		path TEXT NOT NULL,
		metadata TEXT
	)`); err != nil {
		t.Fatalf("create legacy nodes: %v", err)
	}
	if _, err = database.Exec(`CREATE TABLE graph_edges (
		id TEXT PRIMARY KEY,
		project_id TEXT NOT NULL,
		source_id TEXT NOT NULL,
		target_id TEXT NOT NULL,
		relation_type TEXT NOT NULL,
		confidence TEXT NOT NULL DEFAULT 'EXTRACTED',
		source_location TEXT
	)`); err != nil {
		t.Fatalf("create legacy edges: %v", err)
	}

	// Re-run the legacy migration: it must drop the legacy tables AND recreate
	// them with the composite primary key, not leave them missing.
	if err = migrateLegacyGraphSchema(database); err != nil {
		t.Fatalf("migrateLegacyGraphSchema: %v", err)
	}

	nodesPK, err := tablePKInfo(database, "graph_nodes")
	if err != nil {
		t.Fatalf("graph_nodes PK info: %v", err)
	}
	if len(nodesPK) < 2 || nodesPK[0] != "project_id" || nodesPK[1] != "id" {
		t.Errorf("graph_nodes should have composite (project_id, id) PK after migration, got %v", nodesPK)
	}

	edgesPK, err := tablePKInfo(database, "graph_edges")
	if err != nil {
		t.Fatalf("graph_edges PK info: %v", err)
	}
	if len(edgesPK) < 2 || edgesPK[0] != "project_id" || edgesPK[1] != "id" {
		t.Errorf("graph_edges should have composite (project_id, id) PK after migration, got %v", edgesPK)
	}
}

func TestForeignKeyConstraint(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "sv-mem-fk-test")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	dbPath := filepath.Join(tempDir, "test_storage.db")
	database, err := InitDB(dbPath)
	if err != nil {
		t.Fatalf("failed to initialize db: %v", err)
	}
	defer database.Close()

	// Try inserting a memory with a project ID that does not exist in projects table
	_, err = database.Exec(`
		INSERT INTO memories (id, project_id, category, what, why, learned)
		VALUES ('mem-1', 'non-existent-project', 'bugfix', 'what', 'why', 'learned')
	`)

	if err == nil {
		t.Error("expected foreign key constraint violation error, but query succeeded")
	} else {
		// Verify foreign key error message (normally containing 'FOREIGN KEY constraint failed')
		errStr := err.Error()
		if !contains(errStr, "FOREIGN KEY") {
			t.Errorf("expected foreign key constraint error, got: %v", err)
		}
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || s[:len(substr)] == substr || len(s) > len(substr) && (s[1:] == substr || contains(s[1:], substr)))
}

// TestMigrateGraphEdgesCompositePK verifies that a database created with the
// legacy single-column id PRIMARY KEY is rebuilt into the composite
// (project_id, id) PK, and that edges from two projects with identical
// relative paths no longer collide.
func TestMigrateGraphEdgesCompositePK(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "sv-mem-edge-migrate")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	dbPath := filepath.Join(tempDir, "test_storage.db")
	database, err := InitDB(dbPath)
	if err != nil {
		t.Fatalf("failed to init db: %v", err)
	}
	defer database.Close()

	// Simulate a legacy DB: rebuild graph_edges with the old single-column PK.
	if _, dropErr := database.Exec("DROP TABLE IF EXISTS graph_edges"); dropErr != nil {
		t.Fatalf("drop legacy edges: %v", dropErr)
	}
	if _, createErr := database.Exec(`
		CREATE TABLE graph_edges (
			id TEXT PRIMARY KEY,
			project_id TEXT NOT NULL,
			source_id TEXT NOT NULL,
			target_id TEXT NOT NULL,
			relation_type TEXT NOT NULL,
			confidence TEXT NOT NULL DEFAULT 'EXTRACTED',
			source_location TEXT
		)`); createErr != nil {
		t.Fatalf("create legacy edges: %v", createErr)
	}

	// Register two projects and matching nodes so FKs hold.
	for _, p := range []struct{ id, path string }{
		{"proj-A", "/proj/A"},
		{"proj-B", "/proj/B"},
	} {
		if regErr := RegisterProject(database, p.id, p.path, p.path); regErr != nil {
			t.Fatalf("register %s: %v", p.id, regErr)
		}
		for _, n := range []struct{ id, label, path string }{
			{"main.go", "main", "/proj/main.go"},
			{"utils.go", "utils", "/proj/utils.go"},
		} {
			if _, execErr := database.Exec(
				"INSERT OR IGNORE INTO graph_nodes (id, project_id, node_type, label, path, metadata) VALUES (?, ?, 'file', ?, ?, '{}')",
				n.id, p.id, n.label, n.path); execErr != nil {
				t.Fatalf("insert node: %v", execErr)
			}
		}
	}

	// Under the legacy schema only the first project's edge survives because
	// the id (main.go-utils.go-imports) collides across projects: inserting
	// proj-B's edge violates the global UNIQUE/PK on id.
	edgeID := "main.go-utils.go-imports"
	if _, execErr := database.Exec(`
		INSERT INTO graph_edges (id, project_id, source_id, target_id, relation_type, confidence)
		VALUES (?, 'proj-A', 'main.go', 'utils.go', 'imports', 'EXTRACTED')`, edgeID); execErr != nil {
		t.Fatalf("insert legacy edge for proj-A: %v", execErr)
	}
	if _, execErr := database.Exec(`
		INSERT INTO graph_edges (id, project_id, source_id, target_id, relation_type, confidence)
		VALUES (?, 'proj-B', 'main.go', 'utils.go', 'imports', 'EXTRACTED')`, edgeID); execErr == nil {
		t.Error("expected legacy schema to reject the colliding edge id for proj-B")
	}

	var legacyCount int
	if scanErr := database.QueryRow("SELECT COUNT(*) FROM graph_edges").Scan(&legacyCount); scanErr != nil {
		t.Fatalf("count legacy edges: %v", scanErr)
	}
	if legacyCount != 1 {
		t.Fatalf("expected 1 legacy edge (second project dropped), got %d", legacyCount)
	}

	// Now run the migration and re-verify PK shape + insert without collision.
	if migrateErr := migrateGraphEdgesCompositePK(database); migrateErr != nil {
		t.Fatalf("migrateGraphEdgesCompositePK: %v", migrateErr)
	}

	pk, err := tablePKInfo(database, "graph_edges")
	if err != nil {
		t.Fatalf("tablePKInfo: %v", err)
	}
	if len(pk) != 2 {
		t.Fatalf("expected a composite PK of 2 columns, got %v", pk)
	}
	// Both columns must participate in the PK regardless of PRAGMA ordering.
	pkSet := map[string]bool{pk[0]: true, pk[1]: true}
	if !pkSet["project_id"] || !pkSet["id"] {
		t.Fatalf("expected composite PK over [project_id, id], got %v", pk)
	}

	// Inserting the colliding edge for proj-B must now succeed.
	if _, err := database.Exec(`
		INSERT INTO graph_edges (id, project_id, source_id, target_id, relation_type, confidence)
		VALUES (?, 'proj-B', 'main.go', 'utils.go', 'imports', 'EXTRACTED')`, edgeID); err != nil {
		t.Fatalf("insert edge after migration: %v", err)
	}

	var countA, countB int
	if err := database.QueryRow("SELECT COUNT(*) FROM graph_edges WHERE project_id='proj-A'").Scan(&countA); err != nil {
		t.Fatalf("count A: %v", err)
	}
	if err := database.QueryRow("SELECT COUNT(*) FROM graph_edges WHERE project_id='proj-B'").Scan(&countB); err != nil {
		t.Fatalf("count B: %v", err)
	}
	if countA != 1 || countB != 1 {
		t.Fatalf("expected 1 edge per project after migration, got A=%d B=%d", countA, countB)
	}

	// Re-running the migration must be a no-op (idempotent).
	if err := migrateGraphEdgesCompositePK(database); err != nil {
		t.Fatalf("re-run migration: %v", err)
	}
}

func TestMigrateProjectIDFullTablesAndIdempotent(t *testing.T) {
	database, err := InitDB(filepath.Join(t.TempDir(), "migrate_proj.db"))
	if err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	defer database.Close()

	oldID := "legacy-abs-id"
	newID := "portable-home-id"

	if regErr := RegisterProject(database, oldID, "demo", "/Users/alice/work/demo"); regErr != nil {
		t.Fatalf("RegisterProject old: %v", regErr)
	}

	seedStmts := []string{
		`INSERT INTO sessions (id, project_id, directory, status) VALUES ('s1', ?, '/Users/alice/work/demo', 'active')`,
		`INSERT INTO memories (id, project_id, session_id, category, what, why, learned) VALUES ('m1', ?, 's1', 'decision', 'w1', 'y1', 'l1')`,
		`INSERT INTO memories (id, project_id, session_id, category, what, why, learned) VALUES ('m2', ?, 's1', 'standard', 'w2', 'y2', 'l2')`,
		`INSERT INTO memory_relations (id, project_id, source_id, target_id, relation_type) VALUES ('r1', ?, 'm1', 'm2', 'relates_to')`,
		`INSERT INTO user_prompts (id, project_id, session_id, content) VALUES ('p1', ?, 's1', 'hello')`,
		`INSERT INTO changes (id, project_id, slug, title, what) VALUES ('c1', ?, 'slug-1', 'Title', 'Body')`,
		`INSERT INTO spec_requirements (id, project_id, change_id, capability_path, delta_op, requirement) VALUES ('sr1', ?, 'c1', 'cap/a', 'ADDED', 'Req 1')`,
		`INSERT INTO spec_capabilities (id, project_id, capability_path, requirement) VALUES ('sc1', ?, 'cap/a', 'Req 0')`,
		`INSERT INTO graph_nodes (id, project_id, node_type, label, path, metadata) VALUES ('a.go', ?, 'file', 'a.go', 'a.go', '{}')`,
		`INSERT INTO graph_nodes (id, project_id, node_type, label, path, metadata) VALUES ('b.go', ?, 'file', 'b.go', 'b.go', '{}')`,
		`INSERT INTO graph_edges (id, project_id, source_id, target_id, relation_type, confidence) VALUES ('e1', ?, 'a.go', 'b.go', 'imports', 'EXTRACTED')`,
		`INSERT INTO graph_files_meta (project_id, path, mtime_ms, size) VALUES (?, 'a.go', 123, 45)`,
	}
	for _, stmt := range seedStmts {
		if _, execErr := database.Exec(stmt, oldID); execErr != nil {
			t.Fatalf("seed %s: %v", stmt, execErr)
		}
	}

	// Pre-seed a conflicting node/change on newID to verify OR IGNORE merge safety.
	if regErr := RegisterProject(database, newID, "demo", "/Users/bob/work/demo"); regErr != nil {
		t.Fatalf("RegisterProject new: %v", regErr)
	}
	if _, execErr := database.Exec(`INSERT INTO graph_nodes (id, project_id, node_type, label, path, metadata) VALUES ('a.go', ?, 'file', 'a.go', 'a.go', '{}')`, newID); execErr != nil {
		t.Fatalf("seed conflict node: %v", execErr)
	}

	if migErr := MigrateProjectID(database, oldID, newID, "demo", "/Users/bob/work/demo"); migErr != nil {
		t.Fatalf("MigrateProjectID: %v", migErr)
	}

	var oldCount int
	if qErr := database.QueryRow("SELECT COUNT(*) FROM projects WHERE id = ?", oldID).Scan(&oldCount); qErr != nil || oldCount != 0 {
		t.Fatalf("expected old project deleted, count=%d err=%v", oldCount, qErr)
	}

	var newPath string
	if qErr := database.QueryRow("SELECT path FROM projects WHERE id = ?", newID).Scan(&newPath); qErr != nil || newPath != "/Users/bob/work/demo" {
		t.Fatalf("expected updated path on newID, got %q (err=%v)", newPath, qErr)
	}

	checks := []struct {
		table string
		want  int
	}{
		{"memories", 2},
		{"sessions", 1},
		{"memory_relations", 1},
		{"user_prompts", 1},
		{"changes", 1},
		{"spec_requirements", 1},
		{"spec_capabilities", 1},
		{"graph_nodes", 2},
		{"graph_edges", 1},
		{"graph_files_meta", 1},
	}
	for _, chk := range checks {
		var cnt int
		if qErr := database.QueryRow("SELECT COUNT(*) FROM "+chk.table+" WHERE project_id = ?", newID).Scan(&cnt); qErr != nil {
			t.Fatalf("count %s: %v", chk.table, qErr)
		}
		if cnt != chk.want {
			t.Errorf("%s: expected %d row(s) under %s, got %d", chk.table, chk.want, newID, cnt)
		}
	}

	// Idempotent re-run must succeed cleanly.
	if migErr := MigrateProjectID(database, oldID, newID, "demo", "/Users/bob/work/demo"); migErr != nil {
		t.Fatalf("idempotent MigrateProjectID: %v", migErr)
	}
}

func TestMigrateProjectIDSamePath(t *testing.T) {
	database, err := InitDB(filepath.Join(t.TempDir(), "migrate_same_path.db"))
	if err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	defer database.Close()

	oldID := "legacy-same-path-id"
	newID := "portable-same-path-id"
	samePath := "/Users/alice/work/sv-memory"

	if regErr := RegisterProject(database, oldID, "sv-memory", samePath); regErr != nil {
		t.Fatalf("RegisterProject old: %v", regErr)
	}

	seedStmts := []string{
		`INSERT INTO sessions (id, project_id, directory, status) VALUES ('s1', ?, '/Users/alice/work/sv-memory', 'active')`,
		`INSERT INTO memories (id, project_id, session_id, category, what, why, learned) VALUES ('m1', ?, 's1', 'decision', 'w1', 'y1', 'l1')`,
		`INSERT INTO changes (id, project_id, slug, title, what) VALUES ('c1', ?, 'slug-1', 'Title', 'Body')`,
		`INSERT INTO graph_nodes (id, project_id, node_type, label, path, metadata) VALUES ('a.go', ?, 'file', 'a.go', 'a.go', '{}')`,
		`INSERT INTO graph_nodes (id, project_id, node_type, label, path, metadata) VALUES ('b.go', ?, 'file', 'b.go', 'b.go', '{}')`,
		`INSERT INTO graph_edges (id, project_id, source_id, target_id, relation_type, confidence) VALUES ('e1', ?, 'a.go', 'b.go', 'imports', 'EXTRACTED')`,
	}
	for _, stmt := range seedStmts {
		if _, execErr := database.Exec(stmt, oldID); execErr != nil {
			t.Fatalf("seed %s: %v", stmt, execErr)
		}
	}

	// Same-machine upgrade: newID is not registered yet and shares samePath with oldID.
	if migErr := MigrateProjectID(database, oldID, newID, "sv-memory", samePath); migErr != nil {
		t.Fatalf("MigrateProjectID same path: %v", migErr)
	}

	// Subsequent RegisterProject (as run by sv-memory init) must also succeed.
	if regErr := RegisterProject(database, newID, "sv-memory", samePath); regErr != nil {
		t.Fatalf("RegisterProject new after migration: %v", regErr)
	}

	var oldCount int
	if qErr := database.QueryRow("SELECT COUNT(*) FROM projects WHERE id = ?", oldID).Scan(&oldCount); qErr != nil || oldCount != 0 {
		t.Fatalf("expected old project deleted, count=%d err=%v", oldCount, qErr)
	}

	var newPath string
	if qErr := database.QueryRow("SELECT path FROM projects WHERE id = ?", newID).Scan(&newPath); qErr != nil || newPath != samePath {
		t.Fatalf("expected path %q on newID, got %q (err=%v)", samePath, newPath, qErr)
	}

	for _, table := range []string{"sessions", "memories", "changes", "graph_edges"} {
		var cnt int
		if qErr := database.QueryRow("SELECT COUNT(*) FROM "+table+" WHERE project_id = ?", newID).Scan(&cnt); qErr != nil {
			t.Fatalf("count %s: %v", table, qErr)
		}
		if cnt != 1 {
			t.Errorf("%s: expected 1 row under %s, got %d", table, newID, cnt)
		}
	}

	var nodeCnt int
	if qErr := database.QueryRow("SELECT COUNT(*) FROM graph_nodes WHERE project_id = ?", newID).Scan(&nodeCnt); qErr != nil {
		t.Fatalf("count graph_nodes: %v", qErr)
	}
	if nodeCnt != 2 {
		t.Errorf("graph_nodes: expected 2 rows under %s, got %d", newID, nodeCnt)
	}

	// Idempotent re-run must succeed cleanly.
	if migErr := MigrateProjectID(database, oldID, newID, "sv-memory", samePath); migErr != nil {
		t.Fatalf("idempotent MigrateProjectID same path: %v", migErr)
	}
}
