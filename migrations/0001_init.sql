-- EvoTerra initial schema (mirrors internal/storage migrate()).
-- The Go storage layer applies these statements idempotently on open;
-- this file is the human/tooling copy of record.
CREATE TABLE IF NOT EXISTS runs (
    id TEXT PRIMARY KEY, name TEXT NOT NULL, created_at TEXT NOT NULL,
    seed INTEGER NOT NULL, preset TEXT NOT NULL,
    config_json TEXT NOT NULL, status TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS snapshots (
    id INTEGER PRIMARY KEY AUTOINCREMENT, run_id TEXT NOT NULL,
    tick INTEGER NOT NULL, created_at TEXT NOT NULL,
    state_json TEXT NOT NULL, checksum TEXT NOT NULL,
    FOREIGN KEY(run_id) REFERENCES runs(id));
CREATE INDEX IF NOT EXISTS idx_snapshots_run_tick ON snapshots(run_id, tick);
CREATE TABLE IF NOT EXISTS metrics (
    run_id TEXT NOT NULL, tick INTEGER NOT NULL,
    population INTEGER NOT NULL, births INTEGER NOT NULL, deaths INTEGER NOT NULL,
    avg_energy REAL NOT NULL, food_total REAL NOT NULL,
    trait_summary_json TEXT NOT NULL,
    PRIMARY KEY(run_id, tick));
CREATE TABLE IF NOT EXISTS events (
    run_id TEXT NOT NULL, seq INTEGER NOT NULL, tick INTEGER NOT NULL,
    entity_id INTEGER NOT NULL, event_type TEXT NOT NULL, payload_json TEXT NOT NULL,
    PRIMARY KEY(run_id, seq));
