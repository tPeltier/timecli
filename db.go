package main

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

const schema = `
CREATE TABLE IF NOT EXISTS sessions (
  id         INTEGER PRIMARY KEY AUTOINCREMENT,
  job        TEXT NOT NULL,
  task       TEXT NOT NULL,
  started_at DATETIME NOT NULL,
  stopped_at DATETIME,
  duration_s INTEGER
);`

func openDB(path string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, fmt.Errorf("create db dir: %w", err)
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	db.Exec("PRAGMA journal_mode=WAL;")
	db.Exec("PRAGMA synchronous=NORMAL;")

	if _, err := db.Exec(schema); err != nil {
		return nil, fmt.Errorf("init schema: %w", err)
	}
	return db, nil
}

type Session struct {
	ID        int64
	Job       string
	Task      string
	StartedAt time.Time
	StoppedAt sql.NullTime
	DurationS sql.NullInt64
}

func activeSession(db *sql.DB) (*Session, error) {
	row := db.QueryRow(`SELECT id, job, task, started_at FROM sessions WHERE stopped_at IS NULL LIMIT 1`)
	var s Session
	var startedStr string
	err := row.Scan(&s.ID, &s.Job, &s.Task, &startedStr)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	s.StartedAt, err = parseTime(startedStr)
	if err != nil {
		return nil, fmt.Errorf("parse started_at: %w", err)
	}
	return &s, nil
}

func startSession(db *sql.DB, job, task string) error {
	_, err := db.Exec(
		`INSERT INTO sessions (job, task, started_at) VALUES (?, ?, ?)`,
		job, task, time.Now().UTC().Format(time.RFC3339),
	)
	return err
}

func stopSession(db *sql.DB, s *Session) error {
	now := time.Now().UTC()
	_, err := db.Exec(`
		UPDATE sessions
		SET stopped_at = ?,
		    duration_s = strftime('%s', ?) - strftime('%s', started_at)
		WHERE id = ?`,
		now.Format(time.RFC3339), now.Format(time.RFC3339), s.ID,
	)
	return err
}

// timeLayouts to try when parsing stored datetimes.
var timeLayouts = []string{
	time.RFC3339,
	"2006-01-02T15:04:05Z",
	"2006-01-02 15:04:05",
	"2006-01-02T15:04:05",
}

func parseTime(s string) (time.Time, error) {
	for _, layout := range timeLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("unrecognized time format: %q", s)
}

// ReportRow holds aggregated data for a single job+task on a set of dates.
type ReportRow struct {
	JobName  string
	Billable bool
	TaskName string
	// DateHours maps date string (YYYY-MM-DD) → total hours
	DateHours map[string]float64
}

// QueryReport returns aggregated hours per job/task/date for the given range.
// Only completed sessions (non-NULL stopped_at) are included.
func queryReport(db *sql.DB, from, to string) ([]ReportRow, []string, error) {
	rows, err := db.Query(`
		SELECT job, task, date(started_at) as d,
		       SUM(duration_s) / 3600.0 as hours
		FROM sessions
		WHERE stopped_at IS NOT NULL
		  AND date(started_at) >= ?
		  AND date(started_at) <= ?
		GROUP BY job, task, d
		ORDER BY job, task, d`,
		from, to,
	)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	type key struct{ job, task string }
	rowMap := map[key]*ReportRow{}
	dateSet := map[string]struct{}{}
	var order []key

	for rows.Next() {
		var job, task, date string
		var hours float64
		if err := rows.Scan(&job, &task, &date, &hours); err != nil {
			return nil, nil, err
		}
		k := key{job, task}
		if _, ok := rowMap[k]; !ok {
			rowMap[k] = &ReportRow{JobName: job, TaskName: task, DateHours: map[string]float64{}}
			order = append(order, k)
		}
		rowMap[k].DateHours[date] = hours
		dateSet[date] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	// Collect sorted dates that have at least one session.
	dates := sortedKeys(dateSet)

	var result []ReportRow
	for _, k := range order {
		result = append(result, *rowMap[k])
	}
	return result, dates, nil
}
