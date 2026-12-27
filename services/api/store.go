package main

import (
	"context"
	"database/sql"
	"embed"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"time"
)

type Scenario struct {
	ID        string          `json:"id"`
	Title     string          `json:"title"`
	Callsign  string          `json:"callsign"`
	Clearance string          `json:"clearance"`
	Elements  json.RawMessage `json:"elements"`
}

type Evaluation struct {
	Passed   bool            `json:"passed"`
	Score    int             `json:"score"`
	Results  json.RawMessage `json:"results"`
	Feedback string          `json:"feedback"`
	Source   string          `json:"source"` // "ai" or "rules"
}

type Attempt struct {
	ID         int64     `json:"id"`
	ScenarioID string    `json:"scenario_id"`
	Transcript string    `json:"transcript"`
	CreatedAt  time.Time `json:"created_at"`
	Evaluation
}

var errNotFound = errors.New("not found")

type pgStore struct{ db *sql.DB }

func (p *pgStore) Ping(ctx context.Context) error { return p.db.PingContext(ctx) }

const scenarioColumns = `SELECT id, title, callsign, clearance, elements FROM scenarios`

func (p *pgStore) Scenarios(ctx context.Context) ([]Scenario, error) {
	rows, err := p.db.QueryContext(ctx, scenarioColumns+` ORDER BY sort`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Scenario{}
	for rows.Next() {
		var s Scenario
		if err := rows.Scan(&s.ID, &s.Title, &s.Callsign, &s.Clearance, &s.Elements); err != nil {
			return nil, err
		}
		list = append(list, s)
	}
	return list, rows.Err()
}

func (p *pgStore) Scenario(ctx context.Context, id string) (Scenario, error) {
	var s Scenario
	// $1 is a parameter. User input is never pasted into SQL text.
	err := p.db.QueryRowContext(ctx, scenarioColumns+` WHERE id = $1`, id).
		Scan(&s.ID, &s.Title, &s.Callsign, &s.Clearance, &s.Elements)
	if errors.Is(err, sql.ErrNoRows) {
		return s, errNotFound
	}
	return s, err
}

func (p *pgStore) SaveAttempt(ctx context.Context, a *Attempt) error {
	return p.db.QueryRowContext(ctx,
		`INSERT INTO attempts (scenario_id, transcript, passed, score, results, feedback, source)
		 VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id, created_at`,
		a.ScenarioID, a.Transcript, a.Passed, a.Score, []byte(a.Results), a.Feedback, a.Source,
	).Scan(&a.ID, &a.CreatedAt)
}

func (p *pgStore) Attempts(ctx context.Context) ([]Attempt, error) {
	rows, err := p.db.QueryContext(ctx,
		`SELECT id, scenario_id, transcript, created_at, passed, score, results, feedback, source
		 FROM attempts ORDER BY created_at DESC LIMIT 20`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Attempt{}
	for rows.Next() {
		var a Attempt
		if err := rows.Scan(&a.ID, &a.ScenarioID, &a.Transcript, &a.CreatedAt,
			&a.Passed, &a.Score, &a.Results, &a.Feedback, &a.Source); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, rows.Err()
}

//go:embed migrations/*.sql
var migrations embed.FS

// migrate applies each SQL file once, in name order, and records it.
// Everything happens in one transaction: it all succeeds, or nothing changes.
func migrate(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() // does nothing after a successful Commit

	// The lock stops two API copies from migrating at the same time.
	if _, err := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(727)`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations
		(name text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())`); err != nil {
		return err
	}
	files, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	for _, f := range files {
		res, err := tx.ExecContext(ctx,
			`INSERT INTO schema_migrations (name) VALUES ($1) ON CONFLICT DO NOTHING`, f)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			continue
		}
		script, err := migrations.ReadFile(f)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, string(script)); err != nil {
			return err
		}
		slog.Info("migration applied", "file", f)
	}
	return tx.Commit()
}
