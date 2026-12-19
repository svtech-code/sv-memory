package memory

import (
	"database/sql"
	"fmt"
	"strings"
)

// TaskProgress represents the execution state of checklist tasks inside a
// change or markdown block.
type TaskProgress struct {
	Total       int    `json:"total"`
	Completed   int    `json:"completed"`
	Pending     int    `json:"pending"`
	Percent     int    `json:"percent"`
	Summary     string `json:"summary"`                // e.g. "2/4 (50%)" or "" if total == 0
	NextPending string `json:"next_pending,omitempty"` // first pending task text (trimmed, capped)
}

// ParseTaskProgress analyzes markdown task checklists (- [ ] / - [x]) and
// calculates progress metrics. It is token-efficient and lightweight.
func ParseTaskProgress(tasks string) TaskProgress {
	lines := strings.Split(tasks, "\n")
	total := 0
	completed := 0
	nextPending := ""

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if isPendingTask(trimmed) {
			total++
			if nextPending == "" {
				nextPending = TruncateText(stripPendingPrefix(trimmed), 80)
			}
		} else if isCompletedTask(trimmed) {
			total++
			completed++
		}
	}

	if total == 0 {
		return TaskProgress{}
	}

	pending := total - completed
	percent := (completed * 100) / total

	return TaskProgress{
		Total:       total,
		Completed:   completed,
		Pending:     pending,
		Percent:     percent,
		Summary:     fmt.Sprintf("%d/%d (%d%%)", completed, total, percent),
		NextPending: nextPending,
	}
}

func stripPendingPrefix(trimmed string) string {
	for _, prefix := range []string{"- [ ]", "* [ ]"} {
		if strings.HasPrefix(trimmed, prefix) {
			return strings.TrimSpace(strings.TrimPrefix(trimmed, prefix))
		}
	}
	return trimmed
}

// PendingTaskLines returns up to max pending task descriptions from a markdown
// checklist, with checkbox prefixes removed and each line capped at 100 chars.
func PendingTaskLines(tasks string, max int) []string {
	if max <= 0 || tasks == "" {
		return nil
	}
	var out []string
	for _, line := range strings.Split(tasks, "\n") {
		trimmed := strings.TrimSpace(line)
		if !isPendingTask(trimmed) {
			continue
		}
		text := TruncateText(stripPendingPrefix(trimmed), 100)
		if text != "" {
			out = append(out, text)
			if len(out) >= max {
				break
			}
		}
	}
	return out
}

// GetActivePlanAnchor returns a compact 1-line anchor for the first active spec
// change (draft, proposed, or validated) that still has pending checklist tasks.
// Returns "" when no active plan has pending tasks.
func GetActivePlanAnchor(db *sql.DB, projectID string) (string, error) {
	if db == nil || projectID == "" {
		return "", nil
	}
	changes, err := ListChangesByStatus(db, projectID, "")
	if err != nil {
		return "", err
	}
	for _, c := range changes {
		switch c.Status {
		case ChangeStatusDraft, ChangeStatusProposed, ChangeStatusValidated:
			prog := ParseTaskProgress(c.Tasks)
			if prog.Total > 0 && prog.Pending > 0 {
				return fmt.Sprintf("[Active plan: `%s` (%d/%d) | next: %s]", c.Slug, prog.Completed, prog.Total, prog.NextPending), nil
			}
		}
	}
	return "", nil
}

func isPendingTask(s string) bool {
	return strings.HasPrefix(s, "- [ ]") ||
		strings.HasPrefix(s, "* [ ]")
}

func isCompletedTask(s string) bool {
	return strings.HasPrefix(s, "- [x]") ||
		strings.HasPrefix(s, "- [X]") ||
		strings.HasPrefix(s, "* [x]") ||
		strings.HasPrefix(s, "* [X]")
}
