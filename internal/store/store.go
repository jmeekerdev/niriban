// Package store persists niriban's append-only event log and derived tables in SQLite.
package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/jmeekerdev/niriban/internal/event"

	_ "modernc.org/sqlite"
)

// Store wraps the SQLite database.
type Store struct {
	db *sql.DB
}

// migrations are applied in order; index+1 is the schema version.
var migrations = []string{
	`CREATE TABLE events (
		id     INTEGER PRIMARY KEY,
		ts_ms  INTEGER NOT NULL,
		source TEXT    NOT NULL,
		kind   TEXT    NOT NULL,
		uid    INTEGER NOT NULL,
		data   TEXT    NOT NULL
	);
	CREATE INDEX events_ts ON events(ts_ms);
	CREATE INDEX events_source_ts ON events(source, ts_ms);`,
	`CREATE TABLE tasks (
		id         INTEGER PRIMARY KEY,
		key        TEXT UNIQUE,
		title      TEXT    NOT NULL,
		created_ms INTEGER NOT NULL,
		done_ms    INTEGER,
		dropped_ms INTEGER
	);
	CREATE TABLE plan_items (
		day        TEXT    NOT NULL,
		task_id    INTEGER NOT NULL REFERENCES tasks(id),
		pos        INTEGER NOT NULL,
		started_ms INTEGER,
		PRIMARY KEY (day, task_id)
	);
	CREATE TABLE plan_days (day TEXT PRIMARY KEY);`,
}

// Open opens (creating if needed, mode 0600) and migrates the database at path.
func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	f.Close()

	q := url.Values{}
	q.Add("_pragma", "journal_mode(WAL)")
	q.Add("_pragma", "busy_timeout(5000)")
	q.Add("_pragma", "synchronous(NORMAL)")
	q.Add("_pragma", "foreign_keys(ON)")
	db, err := sql.Open("sqlite", "file:"+path+"?"+q.Encode())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) migrate() error {
	var version int
	if err := s.db.QueryRow(`PRAGMA user_version`).Scan(&version); err != nil {
		return err
	}
	for i := version; i < len(migrations); i++ {
		tx, err := s.db.Begin()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(migrations[i]); err != nil {
			tx.Rollback()
			return fmt.Errorf("migration %d: %w", i+1, err)
		}
		if _, err := tx.Exec(fmt.Sprintf(`PRAGMA user_version = %d`, i+1)); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

// Close closes the database.
func (s *Store) Close() error { return s.db.Close() }

// Insert appends events in one transaction.
func (s *Store) Insert(ctx context.Context, evs ...event.Event) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO events(ts_ms, source, kind, uid, data) VALUES (?,?,?,?,?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, e := range evs {
		data, err := e.DataJSON()
		if err != nil {
			return err
		}
		if _, err := stmt.ExecContext(ctx, e.TS.UnixMilli(), e.Source, e.Kind, e.UID, string(data)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Events returns events with from <= ts < to, oldest first.
func (s *Store) Events(ctx context.Context, from, to time.Time) ([]event.Event, error) {
	return s.query(ctx, `SELECT ts_ms, source, kind, uid, data FROM events WHERE ts_ms >= ? AND ts_ms < ? ORDER BY ts_ms, id`,
		from.UnixMilli(), to.UnixMilli())
}

// EventsOfKind returns one source and kind's events logged at or after since, oldest first.
func (s *Store) EventsOfKind(ctx context.Context, source, kind string, since time.Time) ([]event.Event, error) {
	return s.query(ctx, `SELECT ts_ms, source, kind, uid, data FROM events WHERE source = ? AND kind = ? AND ts_ms >= ? ORDER BY ts_ms, id`,
		source, kind, since.UnixMilli())
}

func (s *Store) query(ctx context.Context, q string, args ...any) ([]event.Event, error) {
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []event.Event
	for rows.Next() {
		var (
			ts   int64
			e    event.Event
			data string
		)
		if err := rows.Scan(&ts, &e.Source, &e.Kind, &e.UID, &data); err != nil {
			return nil, err
		}
		e.TS = time.UnixMilli(ts)
		if err := json.Unmarshal([]byte(data), &e.Data); err != nil {
			return nil, fmt.Errorf("event data: %w", err)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// SourceSeen is the latest event time for a (source, uid) pair.
type SourceSeen struct {
	Source string
	UID    int
	Last   time.Time
}

// LastSeen reports the latest event per source and sender UID.
func (s *Store) LastSeen(ctx context.Context) ([]SourceSeen, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT source, uid, MAX(ts_ms) FROM events GROUP BY source, uid ORDER BY source, uid`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SourceSeen
	for rows.Next() {
		var (
			r  SourceSeen
			ts int64
		)
		if err := rows.Scan(&r.Source, &r.UID, &ts); err != nil {
			return nil, err
		}
		r.Last = time.UnixMilli(ts)
		out = append(out, r)
	}
	return out, rows.Err()
}

// Prune deletes raw events older than before and returns how many were removed.
func (s *Store) Prune(ctx context.Context, before time.Time) (int64, error) {
	res, err := s.db.ExecContext(ctx, `DELETE FROM events WHERE ts_ms < ?`, before.UnixMilli())
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// LastWorked finds, for each key, the latest event in [from, to) that names it as its workspace or task.
func (s *Store) LastWorked(ctx context.Context, keys []string, from, to time.Time) (map[string]time.Time, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT COALESCE(json_extract(data, '$.workspace_name'), ''),
			COALESCE(json_extract(data, '$.task'), ''), MAX(ts_ms)
		FROM events WHERE ts_ms >= ? AND ts_ms < ? GROUP BY 1, 2`, from.UnixMilli(), to.UnixMilli())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]time.Time{}
	for rows.Next() {
		var (
			ws, task string
			ms       int64
		)
		if err := rows.Scan(&ws, &task, &ms); err != nil {
			return nil, err
		}
		for _, k := range []string{ws, task} {
			if k != "" && slices.Contains(keys, k) && time.UnixMilli(ms).After(out[k]) {
				out[k] = time.UnixMilli(ms)
			}
		}
	}
	return out, rows.Err()
}
