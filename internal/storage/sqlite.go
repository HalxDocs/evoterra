// Package storage provides SQLite persistence for runs, snapshots,
// sampled metrics, and events. It uses modernc.org/sqlite (pure Go),
// so builds need no CGO and run anywhere Go runs.
package storage

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/HalxDocs/evoterra/internal/simulation"
	_ "modernc.org/sqlite"
)

// RunRecord is the persisted run metadata row.
type RunRecord struct {
	ID        string                 `json:"id"`
	Name      string                 `json:"name"`
	CreatedAt time.Time              `json:"created_at"`
	Seed      int64                  `json:"seed"`
	Preset    string                 `json:"preset"`
	Config    simulation.WorldConfig `json:"config"`
	Status    string                 `json:"status"`
}

// MaxSnapshotsPerRun bounds snapshot retention per run: autosave every 1,000
// ticks must not grow the database forever. Older snapshots are pruned on save.
const MaxSnapshotsPerRun = 5

// Store is a SQLite-backed persistence handle.
type Store struct {
	db *sql.DB
}

// Open opens (creating if needed) the SQLite database at path.
// Use ":memory:" for tests.
func Open(path string) (*Store, error) {
	if path != ":memory:" {
		if dir := filepath.Dir(path); dir != "." && dir != "" {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, fmt.Errorf("create data dir: %w", err)
			}
		}
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // serialize writes; local-first single process
	// Operational pragmas: WAL keeps readers from blocking the autosave
	// writer, busy_timeout avoids spurious "database is locked" errors, and
	// foreign keys enforce the snapshots → runs relation.
	for _, pragma := range []string{
		`PRAGMA journal_mode=WAL`,
		`PRAGMA busy_timeout=5000`,
		`PRAGMA foreign_keys=ON`,
		`PRAGMA synchronous=NORMAL`,
	} {
		if _, err := db.Exec(pragma); err != nil {
			db.Close()
			return nil, fmt.Errorf("%s: %w", pragma, err)
		}
	}
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// Close closes the database.
func (s *Store) Close() error { return s.db.Close() }

func (s *Store) migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS runs (
			id TEXT PRIMARY KEY, name TEXT NOT NULL, created_at TEXT NOT NULL,
			seed INTEGER NOT NULL, preset TEXT NOT NULL,
			config_json TEXT NOT NULL, status TEXT NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS snapshots (
			id INTEGER PRIMARY KEY AUTOINCREMENT, run_id TEXT NOT NULL,
			tick INTEGER NOT NULL, created_at TEXT NOT NULL,
			state_json TEXT NOT NULL, checksum TEXT NOT NULL,
			FOREIGN KEY(run_id) REFERENCES runs(id))`,
		`CREATE INDEX IF NOT EXISTS idx_snapshots_run_tick ON snapshots(run_id, tick)`,
		`CREATE TABLE IF NOT EXISTS metrics (
			run_id TEXT NOT NULL, tick INTEGER NOT NULL,
			population INTEGER NOT NULL, births INTEGER NOT NULL, deaths INTEGER NOT NULL,
			avg_energy REAL NOT NULL, food_total REAL NOT NULL,
			trait_summary_json TEXT NOT NULL,
			PRIMARY KEY(run_id, tick))`,
		`CREATE TABLE IF NOT EXISTS events (
			run_id TEXT NOT NULL, seq INTEGER NOT NULL, tick INTEGER NOT NULL,
			entity_id INTEGER NOT NULL, event_type TEXT NOT NULL, payload_json TEXT NOT NULL,
			PRIMARY KEY(run_id, seq))`,
	}
	for _, q := range stmts {
		if _, err := s.db.Exec(q); err != nil {
			return fmt.Errorf("migrate %q: %w", q, err)
		}
	}
	// Schema version marker (SQLite's built-in user_version) so future
	// migrations can detect the installed schema instead of guessing.
	if _, err := s.db.Exec(`PRAGMA user_version = 1`); err != nil {
		return fmt.Errorf("set schema version: %w", err)
	}
	return nil
}

// SchemaVersion reports the PRAGMA user_version of the database.
func (s *Store) SchemaVersion() (int, error) {
	var v int
	err := s.db.QueryRow(`PRAGMA user_version`).Scan(&v)
	return v, err
}

// CreateRun inserts a run row.
func (s *Store) CreateRun(r RunRecord) error {
	cfgJSON, err := json.Marshal(r.Config)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(
		`INSERT INTO runs(id,name,created_at,seed,preset,config_json,status) VALUES(?,?,?,?,?,?,?)`,
		r.ID, r.Name, r.CreatedAt.UTC().Format(time.RFC3339Nano), r.Seed, r.Preset, string(cfgJSON), r.Status)
	return err
}

// GetRun loads one run row.
func (s *Store) GetRun(id string) (RunRecord, bool, error) {
	row := s.db.QueryRow(`SELECT id,name,created_at,seed,preset,config_json,status FROM runs WHERE id=?`, id)
	return scanRun(row)
}

// ListRuns returns all run rows, newest first.
func (s *Store) ListRuns() ([]RunRecord, error) {
	rows, err := s.db.Query(`SELECT id,name,created_at,seed,preset,config_json,status FROM runs ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RunRecord
	for rows.Next() {
		rec, ok, err := scanRun(rows)
		if err != nil {
			return nil, err
		}
		if ok {
			out = append(out, rec)
		}
	}
	return out, rows.Err()
}

type scanner interface{ Scan(dest ...any) error }

func scanRun(sc scanner) (RunRecord, bool, error) {
	var r RunRecord
	var created, cfgJSON string
	err := sc.Scan(&r.ID, &r.Name, &created, &r.Seed, &r.Preset, &cfgJSON, &r.Status)
	if err == sql.ErrNoRows {
		return r, false, nil
	}
	if err != nil {
		return r, false, err
	}
	r.CreatedAt, _ = time.Parse(time.RFC3339Nano, created)
	if err := json.Unmarshal([]byte(cfgJSON), &r.Config); err != nil {
		return r, false, fmt.Errorf("decode config: %w", err)
	}
	return r, true, nil
}

// SaveSnapshot persists a full world snapshot plus its metrics samples and
// event window in one transaction. Events are replaced (the table mirrors
// the live window) so repeated saves never duplicate rows; metrics upsert
// by (run_id,tick).
func (s *Store) SaveSnapshot(runID string, tick uint64, stateJSON []byte, checksum string,
	metrics []simulation.MetricsSample, events []simulation.Event) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(
		`INSERT INTO snapshots(run_id,tick,created_at,state_json,checksum) VALUES(?,?,?,?,?)`,
		runID, int64(tick), time.Now().UTC().Format(time.RFC3339Nano), string(stateJSON), checksum); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM events WHERE run_id=?`, runID); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM snapshots WHERE run_id=? AND id NOT IN (
		SELECT id FROM snapshots WHERE run_id=? ORDER BY id DESC LIMIT ?)`,
		runID, runID, MaxSnapshotsPerRun); err != nil {
		return err
	}
	evStmt, err := tx.Prepare(`INSERT INTO events(run_id,seq,tick,entity_id,event_type,payload_json) VALUES(?,?,?,?,?,?)`)
	if err != nil {
		return err
	}
	defer evStmt.Close()
	for i, e := range events {
		payload, _ := json.Marshal(e)
		if _, err := evStmt.Exec(runID, i, int64(e.Tick), int64(e.EntityID), e.Type, string(payload)); err != nil {
			return err
		}
	}
	mStmt, err := tx.Prepare(`INSERT INTO metrics(run_id,tick,population,births,deaths,avg_energy,food_total,trait_summary_json)
		VALUES(?,?,?,?,?,?,?,?) ON CONFLICT(run_id,tick) DO UPDATE SET population=excluded.population,
		births=excluded.births, deaths=excluded.deaths, avg_energy=excluded.avg_energy,
		food_total=excluded.food_total, trait_summary_json=excluded.trait_summary_json`)
	if err != nil {
		return err
	}
	defer mStmt.Close()
	for _, m := range metrics {
		traits, _ := json.Marshal(map[string]float64{
			"avg_speed": m.AvgSpeed, "avg_vision": m.AvgVision,
			"avg_metabolism": m.AvgMetabolism, "avg_efficiency": m.AvgEfficiency,
			"median_energy": m.MedianEnergy, "food_eaten": m.FoodEaten, "species_count": float64(m.SpeciesCount),
			"herbivores": float64(m.Herbivores), "carnivores": float64(m.Carnivores),
		})
		if _, err := mStmt.Exec(runID, int64(m.Tick), m.Population, int64(m.Births), int64(m.Deaths),
			m.AvgEnergy, m.FoodTotal, string(traits)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// LatestSnapshot returns the most recent snapshot bytes for a run.
func (s *Store) LatestSnapshot(runID string) ([]byte, uint64, bool, error) {
	var state string
	var tick int64
	err := s.db.QueryRow(
		`SELECT state_json, tick FROM snapshots WHERE run_id=? ORDER BY id DESC LIMIT 1`, runID).
		Scan(&state, &tick)
	if err == sql.ErrNoRows {
		return nil, 0, false, nil
	}
	if err != nil {
		return nil, 0, false, err
	}
	return []byte(state), uint64(tick), true, nil
}

// SetRunStatus updates a run's persisted status label.
func (s *Store) SetRunStatus(runID, status string) error {
	_, err := s.db.Exec(`UPDATE runs SET status=? WHERE id=?`, status, runID)
	return err
}

// MetricRow is one persisted sampled metrics row.
type MetricRow struct {
	Tick         uint64             `json:"tick"`
	Population   int                `json:"population"`
	Births       uint64             `json:"births"`
	Deaths       uint64             `json:"deaths"`
	AvgEnergy    float64            `json:"avg_energy"`
	FoodTotal    float64            `json:"food_total"`
	TraitSummary map[string]float64 `json:"trait_summary"`
}

// EventRow is one persisted event.
type EventRow struct {
	Seq      int             `json:"seq"`
	Tick     uint64          `json:"tick"`
	EntityID uint64          `json:"entity_id"`
	Type     string          `json:"type"`
	Payload  json.RawMessage `json:"payload"`
}

// Metrics returns a run's persisted samples in tick order.
func (s *Store) Metrics(runID string) ([]MetricRow, error) {
	rows, err := s.db.Query(
		`SELECT tick,population,births,deaths,avg_energy,food_total,trait_summary_json
		 FROM metrics WHERE run_id=? ORDER BY tick`, runID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MetricRow
	for rows.Next() {
		var m MetricRow
		var traits string
		if err := rows.Scan(&m.Tick, &m.Population, &m.Births, &m.Deaths, &m.AvgEnergy, &m.FoodTotal, &traits); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(traits), &m.TraitSummary)
		out = append(out, m)
	}
	return out, rows.Err()
}

// Events returns a run's persisted events in sequence order.
func (s *Store) Events(runID string) ([]EventRow, error) {
	rows, err := s.db.Query(
		`SELECT seq,tick,entity_id,event_type,payload_json FROM events WHERE run_id=? ORDER BY seq`, runID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []EventRow
	for rows.Next() {
		var e EventRow
		var payload string
		if err := rows.Scan(&e.Seq, &e.Tick, &e.EntityID, &e.Type, &payload); err != nil {
			return nil, err
		}
		e.Payload = json.RawMessage(payload)
		out = append(out, e)
	}
	return out, rows.Err()
}

// Stats reports row counts so the UI can show how much a local database holds.
type Stats struct {
	Runs      int `json:"runs"`
	Snapshots int `json:"snapshots"`
	Metrics   int `json:"metrics"`
	Events    int `json:"events"`
}

// Stats counts rows in each table.
func (s *Store) Stats() (Stats, error) {
	var st Stats
	counts := []struct {
		query string
		dst   *int
	}{
		{`SELECT COUNT(*) FROM runs`, &st.Runs},
		{`SELECT COUNT(*) FROM snapshots`, &st.Snapshots},
		{`SELECT COUNT(*) FROM metrics`, &st.Metrics},
		{`SELECT COUNT(*) FROM events`, &st.Events},
	}
	for _, c := range counts {
		if err := s.db.QueryRow(c.query).Scan(c.dst); err != nil {
			return st, err
		}
	}
	return st, nil
}
