package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// Task is a unit of work: a Jira ticket (Key set) or an ad-hoc item.
type Task struct {
	ID      int64
	Key     string
	Title   string
	Created time.Time
	Done    time.Time // zero while open
}

// PlanItem is a task planned for a day; Deferrals counts earlier days it was planned.
type PlanItem struct {
	TaskID    int64
	Started   time.Time // zero until started from the board
	Deferrals int
}

// ErrNoTask is returned for an id that names no task.
var ErrNoTask = errors.New("no such task")

// AddTask creates an ad-hoc task, or upserts a ticket by key; a ticket added again is open again.
func (s *Store) AddTask(ctx context.Context, key, title string, now time.Time) (Task, error) {
	var k any
	if key != "" {
		k = key
	}
	var id int64
	err := s.db.QueryRowContext(ctx, `INSERT INTO tasks(key, title, created_ms) VALUES (?,?,?)
		ON CONFLICT(key) DO UPDATE SET title = excluded.title, done_ms = NULL, dropped_ms = NULL
		RETURNING id`, k, title, now.UnixMilli()).Scan(&id)
	if err != nil {
		return Task{}, err
	}
	return s.Task(ctx, id)
}

// Task fetches one task by id.
func (s *Store) Task(ctx context.Context, id int64) (Task, error) {
	ts, err := s.tasks(ctx, `WHERE id = ?`, id)
	if err != nil {
		return Task{}, err
	}
	if len(ts) == 0 {
		return Task{}, ErrNoTask
	}
	return ts[0], nil
}

// Tasks lists tasks not dropped that are open or were done since dayStart, oldest first.
func (s *Store) Tasks(ctx context.Context, dayStart time.Time) ([]Task, error) {
	return s.tasks(ctx, `WHERE dropped_ms IS NULL AND (done_ms IS NULL OR done_ms >= ?) ORDER BY id`, dayStart.UnixMilli())
}

func (s *Store) tasks(ctx context.Context, where string, args ...any) ([]Task, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, COALESCE(key, ''), title, created_ms, done_ms FROM tasks `+where, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Task
	for rows.Next() {
		var (
			t       Task
			created int64
			done    sql.NullInt64
		)
		if err := rows.Scan(&t.ID, &t.Key, &t.Title, &created, &done); err != nil {
			return nil, err
		}
		t.Created = time.UnixMilli(created)
		if done.Valid {
			t.Done = time.UnixMilli(done.Int64)
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// SetDone marks a task done at t.
func (s *Store) SetDone(ctx context.Context, id int64, t time.Time) error {
	return s.execOne(ctx, `UPDATE tasks SET done_ms = ? WHERE id = ?`, t.UnixMilli(), id)
}

// Reopen clears a task's done mark.
func (s *Store) Reopen(ctx context.Context, id int64) error {
	return s.execOne(ctx, `UPDATE tasks SET done_ms = NULL WHERE id = ?`, id)
}

// DropTask hides a task from the board and from carry-over.
func (s *Store) DropTask(ctx context.Context, id int64, t time.Time) error {
	return s.execOne(ctx, `UPDATE tasks SET dropped_ms = ? WHERE id = ?`, t.UnixMilli(), id)
}

func (s *Store) execOne(ctx context.Context, q string, args ...any) error {
	res, err := s.db.ExecContext(ctx, q, args...)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNoTask
	}
	return nil
}

// Plan lists a day's planned tasks in order.
func (s *Store) Plan(ctx context.Context, day string) ([]PlanItem, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT p.task_id, p.started_ms,
			(SELECT COUNT(*) FROM plan_items e WHERE e.task_id = p.task_id AND e.day < p.day)
		FROM plan_items p WHERE p.day = ? ORDER BY p.pos`, day)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PlanItem
	for rows.Next() {
		var (
			it      PlanItem
			started sql.NullInt64
		)
		if err := rows.Scan(&it.TaskID, &started, &it.Deferrals); err != nil {
			return nil, err
		}
		if started.Valid {
			it.Started = time.UnixMilli(started.Int64)
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

// OpenPlanned counts a day's planned tasks that are neither done nor dropped.
func (s *Store) OpenPlanned(ctx context.Context, day string) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM plan_items p JOIN tasks t ON t.id = p.task_id
		WHERE p.day = ? AND t.done_ms IS NULL AND t.dropped_ms IS NULL`, day).Scan(&n)
	return n, err
}

// SetPlan makes ids the day's plan in that order, keeping each remaining item's start time.
func (s *Store) SetPlan(ctx context.Context, day string, ids []int64) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `CREATE TEMP TABLE IF NOT EXISTS keep(id INTEGER PRIMARY KEY); DELETE FROM keep`); err != nil {
			return err
		}
		for i, id := range ids {
			if _, err := tx.ExecContext(ctx, `INSERT INTO plan_items(day, task_id, pos) VALUES (?,?,?)
				ON CONFLICT(day, task_id) DO UPDATE SET pos = excluded.pos`, day, id, i); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO keep(id) VALUES (?)`, id); err != nil {
				return err
			}
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM plan_items WHERE day = ? AND task_id NOT IN (SELECT id FROM keep)`, day)
		return err
	})
}

// Start records that a task was started on day, adding it to the end of the plan if absent.
func (s *Store) Start(ctx context.Context, day string, id int64, t time.Time) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO plan_items(day, task_id, pos, started_ms)
		VALUES (?, ?, (SELECT COALESCE(MAX(pos), -1) + 1 FROM plan_items WHERE day = ?), ?)
		ON CONFLICT(day, task_id) DO UPDATE SET started_ms = COALESCE(started_ms, excluded.started_ms)`,
		day, id, day, t.UnixMilli())
	return err
}

// CarryOver copies the latest earlier plan's unfinished tasks into day, once per day.
func (s *Store) CarryOver(ctx context.Context, day string) error {
	return s.tx(ctx, func(tx *sql.Tx) error {
		res, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO plan_days(day) VALUES (?)`, day)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return nil
		}
		_, err = tx.ExecContext(ctx, `INSERT OR IGNORE INTO plan_items(day, task_id, pos)
			SELECT ?, p.task_id, p.pos FROM plan_items p JOIN tasks t ON t.id = p.task_id
			WHERE p.day = (SELECT MAX(day) FROM plan_items WHERE day < ?)
			  AND t.done_ms IS NULL AND t.dropped_ms IS NULL`, day, day)
		return err
	})
}

func (s *Store) tx(ctx context.Context, f func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := f(tx); err != nil {
		return err
	}
	return tx.Commit()
}
