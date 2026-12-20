package db

import (
	"database/sql"
	"fmt"
)

func InitDB(dbPath string) (*sql.DB, error) {
	db, err := openDBWithTuning(dbPath, true)
	if err != nil {
		return nil, fmt.Errorf("failed to open database at %s: %w", dbPath, err)
	}

	if err := applyMigrations(db); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

func RegisterProject(db *sql.DB, id, name, path string) error {
	query := `
	INSERT INTO projects (id, name, path)
	VALUES (?, ?, ?)
	ON CONFLICT(id) DO UPDATE SET
		name = excluded.name,
		path = excluded.path;
	`
	_, err := db.Exec(query, id, name, path)
	if err != nil {
		return fmt.Errorf("failed to register project %s: %w", name, err)
	}
	return nil
}

// MigrateProjectID atomically and idempotently migrates all rows belonging to
// oldID (e.g. a pre-$HOME-normalized project ID) to newID across every
// project-scoped table, then removes oldID from projects. Uses
// PRAGMA defer_foreign_keys = ON so composite foreign keys (such as graph_edges
// referencing graph_nodes) remain valid at transaction commit, and UPDATE OR
// IGNORE on tables with composite PKs/UNIQUE constraints so merging into an
// existing target project never fails.
func MigrateProjectID(db *sql.DB, oldID, newID, name, projPath string) error {
	if db == nil || oldID == "" || newID == "" || oldID == newID {
		return nil
	}

	var exists int
	if err := db.QueryRow("SELECT 1 FROM projects WHERE id = ?", oldID).Scan(&exists); err != nil {
		if err == sql.ErrNoRows {
			return nil
		}
		return fmt.Errorf("failed checking legacy project %s: %w", oldID, err)
	}

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin project migration tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec("PRAGMA defer_foreign_keys = ON"); err != nil {
		return fmt.Errorf("failed setting defer_foreign_keys: %w", err)
	}

	// Release the UNIQUE(path) constraint on oldID before inserting newID,
	// without deleting oldID yet (which would trigger ON DELETE CASCADE).
	if _, err := tx.Exec("UPDATE projects SET path = ? WHERE id = ?", "__migrating__:"+oldID, oldID); err != nil {
		return fmt.Errorf("failed releasing legacy project path %s: %w", oldID, err)
	}

	if _, err := tx.Exec(`
		INSERT INTO projects (id, name, path)
		VALUES (?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name = excluded.name,
			path = excluded.path`, newID, name, projPath); err != nil {
		return fmt.Errorf("failed upserting target project %s: %w", newID, err)
	}

	stmts := []string{
		"UPDATE memories SET project_id = ? WHERE project_id = ?",
		"UPDATE sessions SET project_id = ? WHERE project_id = ?",
		"UPDATE memory_relations SET project_id = ? WHERE project_id = ?",
		"UPDATE user_prompts SET project_id = ? WHERE project_id = ?",
		"UPDATE OR IGNORE changes SET project_id = ? WHERE project_id = ?",
		"UPDATE spec_requirements SET project_id = ? WHERE project_id = ?",
		"UPDATE OR IGNORE spec_capabilities SET project_id = ? WHERE project_id = ?",
		"UPDATE OR IGNORE graph_nodes SET project_id = ? WHERE project_id = ?",
		"UPDATE OR IGNORE graph_edges SET project_id = ? WHERE project_id = ?",
		"UPDATE OR IGNORE graph_files_meta SET project_id = ? WHERE project_id = ?",
	}
	for _, stmt := range stmts {
		if _, err := tx.Exec(stmt, newID, oldID); err != nil {
			return fmt.Errorf("migration step failed (%s): %w", stmt, err)
		}
	}

	if _, err := tx.Exec("DELETE FROM projects WHERE id = ?", oldID); err != nil {
		return fmt.Errorf("failed deleting legacy project %s: %w", oldID, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed committing project migration: %w", err)
	}
	return nil
}
