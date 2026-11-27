// Package store owns the SQLite database: opening, migrations and small
// shared helpers. All SQL elsewhere is parameterized.
package store

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

// Schema is applied idempotently on open. Codes are TEXT to keep leading
// zeros and letters. Dates are TEXT YYYY-MM-DD or NULL when unknown.
const Schema = `
CREATE TABLE IF NOT EXISTS sources (
  id          TEXT PRIMARY KEY,
  publisher   TEXT NOT NULL,
  title       TEXT NOT NULL,
  url         TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS source_versions (
  id                  INTEGER PRIMARY KEY AUTOINCREMENT,
  source_id           TEXT NOT NULL REFERENCES sources(id),
  url                 TEXT NOT NULL,
  final_url           TEXT NOT NULL,
  fetched_at          TEXT NOT NULL,
  content_type        TEXT,
  byte_size           INTEGER NOT NULL,
  sha256              TEXT NOT NULL,
  text_sha256         TEXT,
  extraction_status   TEXT NOT NULL,
  publication_date    TEXT,
  effective_date      TEXT,
  implementation_date TEXT,
  dates_origin        TEXT,
  excerpt             TEXT,
  raw_path            TEXT NOT NULL,
  UNIQUE (source_id, sha256)
);

CREATE TABLE IF NOT EXISTS rule_versions (
  id            TEXT PRIMARY KEY,
  kind          TEXT NOT NULL CHECK (kind IN ('cms_import','fictional_fixture')),
  label         TEXT NOT NULL,
  file_name     TEXT,
  file_sha256   TEXT,
  filter        TEXT NOT NULL,
  rows_read     INTEGER NOT NULL,
  rows_kept     INTEGER NOT NULL,
  rows_skipped  INTEGER NOT NULL,
  rows_rejected INTEGER NOT NULL,
  duplicates    INTEGER NOT NULL,
  imported_at   TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS rule_rows (
  version_id         TEXT NOT NULL REFERENCES rule_versions(id) ON DELETE CASCADE,
  row_key            TEXT NOT NULL,
  col1               TEXT NOT NULL,
  col2               TEXT NOT NULL,
  prior_1996         INTEGER NOT NULL DEFAULT 0,
  effective_date     TEXT NOT NULL,
  deletion_date      TEXT,
  modifier_indicator TEXT NOT NULL,
  rationale          TEXT,
  PRIMARY KEY (version_id, row_key)
);

CREATE TABLE IF NOT EXISTS synthetic_claims (
  id           TEXT PRIMARY KEY CHECK (id LIKE 'SYN-%'),
  fixture_set  TEXT NOT NULL,
  synthetic    INTEGER NOT NULL CHECK (synthetic = 1),
  data         TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS simulation_runs (
  id                 TEXT PRIMARY KEY,
  fixture_set        TEXT NOT NULL,
  baseline_version   TEXT NOT NULL,
  candidate_version  TEXT NOT NULL,
  created_at         TEXT NOT NULL,
  result             TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS classifications (
  id                INTEGER PRIMARY KEY AUTOINCREMENT,
  source_version_id INTEGER NOT NULL REFERENCES source_versions(id),
  text_sha256       TEXT NOT NULL,
  schema_version    TEXT NOT NULL,
  provider          TEXT NOT NULL,
  created_at        TEXT NOT NULL,
  result            TEXT NOT NULL,
  UNIQUE (text_sha256, schema_version, provider)
);

CREATE TABLE IF NOT EXISTS proposals (
  id          TEXT PRIMARY KEY,
  created_at  TEXT NOT NULL,
  status      TEXT NOT NULL CHECK (status IN ('draft','publishing','published','unknown','failed')),
  target_repo TEXT NOT NULL,
  title       TEXT NOT NULL,
  body        TEXT NOT NULL,
  content     TEXT NOT NULL,
  digest      TEXT NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS usage_ledger (
  id        INTEGER PRIMARY KEY AUTOINCREMENT,
  provider  TEXT NOT NULL,
  at        TEXT NOT NULL,
  status    TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS external_actions (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  proposal_id  TEXT NOT NULL UNIQUE REFERENCES proposals(id),
  digest       TEXT NOT NULL,
  kind         TEXT NOT NULL,
  status       TEXT NOT NULL,
  started_at   TEXT NOT NULL,
  finished_at  TEXT,
  result_url   TEXT,
  result_id    TEXT,
  error        TEXT
);
`

// Open opens (creating if needed) the database at path and applies the schema.
func Open(ctx context.Context, path string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	dsn := fmt.Sprintf("file:%s?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)", path)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // single-writer strategy
	if _, err := db.ExecContext(ctx, Schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("apply schema: %w", err)
	}
	for _, m := range migrations {
		if _, err := db.ExecContext(ctx, m); err != nil && !strings.Contains(err.Error(), "duplicate column") {
			db.Close()
			return nil, fmt.Errorf("migrate: %w", err)
		}
	}
	return db, nil
}

// migrations add columns to databases created by older builds.
var migrations = []string{
	`ALTER TABLE rule_versions ADD COLUMN files TEXT`,
	`ALTER TABLE rule_versions ADD COLUMN col1_ranges TEXT`,
}

// Now returns the current UTC time in RFC 3339. Tests can replace it.
var Now = func() string { return time.Now().UTC().Format(time.RFC3339) }
