package memory

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Stats holds aggregate statistics about project memories.
type Stats struct {
	TotalMemories    int            `json:"total_memories"`
	DeletedMemories  int            `json:"deleted_memories"`
	ByCategory       map[string]int `json:"by_category"`
	TotalSessions    int            `json:"total_sessions"`
	ActiveSessions   int            `json:"active_sessions"`
	TotalRelations   int            `json:"total_relations"`
	TotalPrompts     int            `json:"total_prompts"`
	Recent24h        int            `json:"recent_24h"`
	FragmentedTopics int            `json:"fragmented_topics"`
	CompactionNeeded bool           `json:"compaction_needed"`
}

// DiagnosticsResult holds a single diagnostic check outcome.
type DiagnosticsResult struct {
	Check   string `json:"check"`
	Status  string `json:"status"` // "pass" | "warn" | "fail"
	Message string `json:"message"`
}

// ProjectInfo holds summary data for a registered project.
type ProjectInfo struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Path         string `json:"path"`
	MemoryCount  int    `json:"memory_count"`
	SessionCount int    `json:"session_count"`
}

// GetStats returns aggregate statistics for the given project.
func GetStats(db *sql.DB, projectID string) (*Stats, error) {
	stats := &Stats{
		ByCategory: make(map[string]int),
	}

	if err := db.QueryRow("SELECT COUNT(*) FROM memories WHERE project_id = ? AND deleted_at IS NULL", projectID).Scan(&stats.TotalMemories); err != nil {
		return nil, fmt.Errorf("failed to count memories: %w", err)
	}

	if err := db.QueryRow("SELECT COUNT(*) FROM memories WHERE project_id = ? AND deleted_at IS NOT NULL", projectID).Scan(&stats.DeletedMemories); err != nil {
		return nil, fmt.Errorf("failed to count deleted memories: %w", err)
	}

	catRows, err := db.Query("SELECT category, COUNT(*) FROM memories WHERE project_id = ? AND deleted_at IS NULL GROUP BY category ORDER BY COUNT(*) DESC", projectID)
	if err != nil {
		return nil, fmt.Errorf("failed to query categories: %w", err)
	}
	defer catRows.Close()
	for catRows.Next() {
		var cat string
		var count int
		if err := catRows.Scan(&cat, &count); err != nil {
			return nil, fmt.Errorf("failed scanning category row: %w", err)
		}
		stats.ByCategory[cat] = count
	}
	if err := catRows.Err(); err != nil {
		return nil, err
	}

	if err := db.QueryRow("SELECT COUNT(*) FROM sessions WHERE project_id = ?", projectID).Scan(&stats.TotalSessions); err != nil {
		return nil, fmt.Errorf("failed to count sessions: %w", err)
	}

	if err := db.QueryRow("SELECT COUNT(*) FROM sessions WHERE project_id = ? AND status = 'active'", projectID).Scan(&stats.ActiveSessions); err != nil {
		return nil, fmt.Errorf("failed to count active sessions: %w", err)
	}

	if err := db.QueryRow("SELECT COUNT(*) FROM memory_relations WHERE project_id = ?", projectID).Scan(&stats.TotalRelations); err != nil {
		return nil, fmt.Errorf("failed to count relations: %w", err)
	}

	if err := db.QueryRow("SELECT COUNT(*) FROM user_prompts WHERE project_id = ?", projectID).Scan(&stats.TotalPrompts); err != nil {
		return nil, fmt.Errorf("failed to count user prompts: %w", err)
	}

	cutoff := time.Now().Add(-24 * time.Hour)
	if err := db.QueryRow("SELECT COUNT(*) FROM memories WHERE project_id = ? AND deleted_at IS NULL AND created_at > ?", projectID, cutoff).Scan(&stats.Recent24h); err != nil {
		return nil, fmt.Errorf("failed to count recent memories: %w", err)
	}

	if health, needed, chkErr := CheckCompactionHealth(db, projectID, DefaultCompactionThreshold); chkErr == nil && health != nil {
		stats.FragmentedTopics = health.FragmentedTopics
		stats.CompactionNeeded = needed
	}

	return stats, nil
}

// ListProjects returns all registered projects with their memory and session counts.
func ListProjects(db *sql.DB) ([]*ProjectInfo, error) {
	rows, err := db.Query(`
		SELECT p.id, p.name, p.path,
			(SELECT COUNT(*) FROM memories m WHERE m.project_id = p.id AND m.deleted_at IS NULL) as mem_count,
			(SELECT COUNT(*) FROM sessions s WHERE s.project_id = p.id) as sess_count
		FROM projects p
		ORDER BY p.name ASC`)
	if err != nil {
		return nil, fmt.Errorf("failed to list projects: %w", err)
	}
	defer rows.Close()

	var projects []*ProjectInfo
	for rows.Next() {
		var p ProjectInfo
		if err := rows.Scan(&p.ID, &p.Name, &p.Path, &p.MemoryCount, &p.SessionCount); err != nil {
			return nil, fmt.Errorf("failed scanning project row: %w", err)
		}
		projects = append(projects, &p)
	}
	return projects, rows.Err()
}

// PruneProjects removes projects that have zero memories.
// Returns the IDs of pruned projects.
func PruneProjects(db *sql.DB) ([]string, error) {
	projects, err := ListProjects(db)
	if err != nil {
		return nil, err
	}

	var pruned []string
	for _, p := range projects {
		if p.MemoryCount == 0 && p.SessionCount == 0 {
			if _, err := db.Exec("DELETE FROM projects WHERE id=?", p.ID); err != nil {
				return pruned, fmt.Errorf("failed to prune project %s: %w", p.ID, err)
			}
			pruned = append(pruned, p.ID)
		}
	}
	return pruned, nil
}

// ConsolidateProjects moves all memories and sessions from sourceProjectID
// to targetProjectID, then removes the source project. Returns counts of
// moved memories and sessions.
func ConsolidateProjects(db *sql.DB, sourceID, targetID string) (movedMemories int, movedSessions int, err error) {
	var srcName, tgtName string
	if srcErr := db.QueryRow("SELECT name FROM projects WHERE id=?", sourceID).Scan(&srcName); srcErr != nil {
		return 0, 0, fmt.Errorf("source project %s not found", sourceID)
	}
	if tgtErr := db.QueryRow("SELECT name FROM projects WHERE id=?", targetID).Scan(&tgtName); tgtErr != nil {
		return 0, 0, fmt.Errorf("target project %s not found", targetID)
	}

	tx, err := db.Begin()
	if err != nil {
		return 0, 0, err
	}
	defer tx.Rollback()

	if _, fkErr := tx.Exec("PRAGMA defer_foreign_keys = ON"); fkErr != nil {
		return 0, 0, fmt.Errorf("failed setting defer_foreign_keys: %w", fkErr)
	}

	res, err := tx.Exec("UPDATE memories SET project_id=? WHERE project_id=?", targetID, sourceID)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to move memories: %w", err)
	}
	memN, _ := res.RowsAffected()
	movedMemories = int(memN)

	res, err = tx.Exec("UPDATE sessions SET project_id=? WHERE project_id=?", targetID, sourceID)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to move sessions: %w", err)
	}
	sessN, _ := res.RowsAffected()
	movedSessions = int(sessN)

	extraStmts := []string{
		"UPDATE memory_relations SET project_id=? WHERE project_id=?",
		"UPDATE user_prompts SET project_id=? WHERE project_id=?",
		"UPDATE OR IGNORE changes SET project_id=? WHERE project_id=?",
		"UPDATE spec_requirements SET project_id=? WHERE project_id=?",
		"UPDATE OR IGNORE spec_capabilities SET project_id=? WHERE project_id=?",
		"UPDATE OR IGNORE graph_nodes SET project_id=? WHERE project_id=?",
		"UPDATE OR IGNORE graph_edges SET project_id=? WHERE project_id=?",
		"UPDATE OR IGNORE graph_files_meta SET project_id=? WHERE project_id=?",
	}
	for _, stmt := range extraStmts {
		if _, err := tx.Exec(stmt, targetID, sourceID); err != nil {
			return 0, 0, fmt.Errorf("failed consolidating (%s): %w", stmt, err)
		}
	}

	if _, err := tx.Exec("DELETE FROM projects WHERE id=?", sourceID); err != nil {
		return 0, 0, fmt.Errorf("failed to delete source project: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, 0, err
	}

	return movedMemories, movedSessions, nil
}

// diagAdd records a single diagnostic result.
type diagAdd func(check, status, msg string)

// RunDiagnostics performs read-only health checks on the project setup.
// Returns a list of check results with status pass/warn/fail.
func RunDiagnostics(db *sql.DB, projectID, projPath, dbPath string) []DiagnosticsResult {
	var results []DiagnosticsResult
	add := func(check, status, msg string) {
		results = append(results, DiagnosticsResult{Check: check, Status: status, Message: msg})
	}

	if !checkDatabaseFile(add, dbPath) {
		return results
	}
	if !checkDatabaseConnection(add, db) {
		return results
	}
	checkRequiredTables(add, db)
	checkRequiredTriggers(add, db)
	checkProjectRegistered(add, db, projectID)
	checkProjectWritable(add, projPath)
	checkChunkDirectory(add, projPath)
	checkFTS5(add, db)
	checkCompactionHealth(add, db, projectID)
	return results
}

// checkDatabaseFile verifies the database file exists; false aborts subsequent checks.
func checkDatabaseFile(add diagAdd, dbPath string) bool {
	if _, err := os.Stat(dbPath); err != nil {
		add("database_file", "fail", fmt.Sprintf("Database file not found at %s: %v", dbPath, err))
		return false
	}
	add("database_file", "pass", fmt.Sprintf("Database file found at %s", dbPath))
	return true
}

// checkDatabaseConnection pings the database; false aborts subsequent checks.
func checkDatabaseConnection(add diagAdd, db *sql.DB) bool {
	if err := db.Ping(); err != nil {
		add("database_connection", "fail", fmt.Sprintf("Cannot ping database: %v", err))
		return false
	}
	add("database_connection", "pass", "Database connection is alive")
	return true
}

// checkRequiredTables verifies every required table (including FTS virtual tables).
func checkRequiredTables(add diagAdd, db *sql.DB) {
	requiredTables := []string{
		"projects", "memories", "memories_fts",
		"sessions", "memory_relations",
		"graph_nodes", "graph_edges", "graph_files_meta",
	}
	for _, table := range requiredTables {
		checkTable(add, db, table)
	}
}

// checkTable verifies one table exists, falling back to a name-only lookup for
// FTS virtual tables.
func checkTable(add diagAdd, db *sql.DB, table string) {
	var found int
	if err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&found); err != nil {
		add("table_"+table, "fail", fmt.Sprintf("Error checking table %s: %v", table, err))
		return
	}
	if found == 0 {
		if err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE name=?", table).Scan(&found); err != nil {
			add("table_"+table, "fail", fmt.Sprintf("Error checking virtual table %s: %v", table, err))
			return
		}
	}
	if found > 0 {
		add("table_"+table, "pass", fmt.Sprintf("Table %s exists", table))
	} else {
		add("table_"+table, "fail", fmt.Sprintf("Table %s is missing", table))
	}
}

// checkRequiredTriggers verifies the FTS5 sync triggers exist.
func checkRequiredTriggers(add diagAdd, db *sql.DB) {
	for _, trig := range []string{"memories_ai", "memories_ad", "memories_au"} {
		var found int
		if err := db.QueryRow("SELECT COUNT(*) FROM sqlite_master WHERE type='trigger' AND name=?", trig).Scan(&found); err != nil {
			add("trigger_"+trig, "fail", fmt.Sprintf("Error checking trigger %s: %v", trig, err))
			continue
		}
		if found > 0 {
			add("trigger_"+trig, "pass", fmt.Sprintf("Trigger %s exists", trig))
		} else {
			add("trigger_"+trig, "warn", fmt.Sprintf("Trigger %s is missing — FTS5 sync may be incomplete", trig))
		}
	}
}

// checkProjectRegistered verifies the project row exists.
func checkProjectRegistered(add diagAdd, db *sql.DB, projectID string) {
	var projCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM projects WHERE id=?", projectID).Scan(&projCount); err != nil {
		add("project_registered", "fail", fmt.Sprintf("Error querying project: %v", err))
	} else if projCount > 0 {
		add("project_registered", "pass", "Project is registered in database")
	} else {
		add("project_registered", "fail", "Project is not registered — run 'sv-memory init'")
	}
}

// checkProjectWritable verifies the project path accepts a write.
func checkProjectWritable(add diagAdd, projPath string) {
	tmpFile := filepath.Join(projPath, ".sv-memory-write-test")
	if err := os.WriteFile(tmpFile, []byte{}, 0644); err != nil {
		add("project_path_writable", "fail", fmt.Sprintf("Project path is not writable: %v", err))
		return
	}
	os.Remove(tmpFile)
	add("project_path_writable", "pass", "Project path is writable")
}

// checkChunkDirectory reports the state of the git-synced chunk directory.
func checkChunkDirectory(add diagAdd, projPath string) {
	chunkDir := filepath.Join(projPath, ".sv-memory", "chunks")
	fi, err := os.Stat(chunkDir)
	if err == nil {
		if fi.IsDir() {
			entries, _ := os.ReadDir(chunkDir)
			jsonCount := 0
			for _, e := range entries {
				if !e.IsDir() && strings.HasSuffix(e.Name(), ".json") {
					jsonCount++
				}
			}
			add("chunk_directory", "pass", fmt.Sprintf("Chunk directory exists with %d JSON files", jsonCount))
		}
		return
	}
	if os.IsNotExist(err) {
		if _, legacyErr := os.Stat(filepath.Join(projPath, ".sv-memory", "memories.json")); legacyErr == nil {
			add("chunk_directory", "warn", "Using legacy memories.json (no chunk directory)")
		} else {
			add("chunk_directory", "warn", "No sync directory found — run 'sv-memory sync' after first save")
		}
		return
	}
	add("chunk_directory", "warn", fmt.Sprintf("Cannot stat chunk directory: %v", err))
}

// checkFTS5 verifies the full-text index is queryable.
func checkFTS5(add diagAdd, db *sql.DB) {
	var ftsCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM memories_fts").Scan(&ftsCount); err != nil {
		add("fts5_healthy", "fail", fmt.Sprintf("FTS5 query failed: %v", err))
		return
	}
	add("fts5_healthy", "pass", fmt.Sprintf("FTS5 is healthy (%d indexed rows)", ftsCount))
}

// checkCompactionHealth reports topic-key fragmentation status.
func checkCompactionHealth(add diagAdd, db *sql.DB, projectID string) {
	health, _, chkErr := CheckCompactionHealth(db, projectID, DefaultCompactionThreshold)
	if chkErr != nil {
		add("compaction_health", "warn", fmt.Sprintf("Error checking compaction health: %v", chkErr))
	} else if health.NeedsCompaction {
		add("compaction_health", "warn", fmt.Sprintf("%d fragmented topic keys detected (%d candidate memories) — run 'sv-memory compact' or 'sv_mem_compact'", health.FragmentedTopics, health.TotalFragmentedMemories))
	} else {
		add("compaction_health", "pass", fmt.Sprintf("Memory compaction health is good (%d fragmented topics, threshold %d)", health.FragmentedTopics, health.Threshold))
	}
}
