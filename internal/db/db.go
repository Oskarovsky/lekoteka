// Package db otwiera SQLite (modernc, bez CGO) i trzyma schemat Lekoteki:
// konta, profile rodziny, leki z harmonogramem, wygenerowane dawki (dose) do
// odhaczania oraz subskrypcje push do przypominania.
package db

import (
	"fmt"

	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

func Open(path string) (*sqlx.DB, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)", path)
	database, err := sqlx.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	if err := database.Ping(); err != nil {
		return nil, err
	}
	if _, err := database.Exec(schema); err != nil {
		return nil, fmt.Errorf("schema: %w", err)
	}
	return database, nil
}

const schema = `
CREATE TABLE IF NOT EXISTS users (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	email         TEXT NOT NULL UNIQUE,
	password_hash TEXT NOT NULL,
	name          TEXT NOT NULL DEFAULT '',
	created_at    TEXT NOT NULL DEFAULT (datetime('now'))
);

-- Profile leczonych osób (self/dziecko/inny). Reminder dotyczy profilu, odhacza konto.
CREATE TABLE IF NOT EXISTS family_members (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	name       TEXT NOT NULL,
	relation   TEXT NOT NULL DEFAULT 'self',  -- self | child | other
	created_at TEXT NOT NULL DEFAULT (datetime('now'))
);
CREATE INDEX IF NOT EXISTS idx_members_user ON family_members(user_id);

CREATE TABLE IF NOT EXISTS medications (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	member_id   INTEGER NOT NULL REFERENCES family_members(id) ON DELETE CASCADE,
	name        TEXT NOT NULL,
	dosage      TEXT NOT NULL DEFAULT '',     -- np. "1 tabletka 500 mg"
	notes       TEXT NOT NULL DEFAULT '',
	active      INTEGER NOT NULL DEFAULT 1,
	start_date  TEXT NOT NULL DEFAULT (date('now')),
	end_date    TEXT,                          -- NULL = bezterminowo
	created_at  TEXT NOT NULL DEFAULT (datetime('now'))
);
CREATE INDEX IF NOT EXISTS idx_meds_member ON medications(member_id);

-- Pory dnia przyjmowania leku (harmonogram). Na razie: codziennie o tych godzinach.
CREATE TABLE IF NOT EXISTS med_times (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	medication_id INTEGER NOT NULL REFERENCES medications(id) ON DELETE CASCADE,
	time_of_day   TEXT NOT NULL                -- "HH:MM"
);
CREATE INDEX IF NOT EXISTS idx_medtimes_med ON med_times(medication_id);

-- Konkretne dawki do odhaczenia (generowane z med_times). Serce trackera.
CREATE TABLE IF NOT EXISTS doses (
	id               INTEGER PRIMARY KEY AUTOINCREMENT,
	medication_id    INTEGER NOT NULL REFERENCES medications(id) ON DELETE CASCADE,
	member_id        INTEGER NOT NULL REFERENCES family_members(id) ON DELETE CASCADE,
	due_at           TEXT NOT NULL,            -- "YYYY-MM-DD HH:MM"
	status           TEXT NOT NULL DEFAULT 'pending', -- pending | taken | skipped | missed
	taken_at         TEXT,
	last_reminded_at TEXT,
	reminder_count   INTEGER NOT NULL DEFAULT 0,
	created_at       TEXT NOT NULL DEFAULT (datetime('now')),
	UNIQUE (medication_id, due_at)
);
CREATE INDEX IF NOT EXISTS idx_doses_due ON doses(due_at);
CREATE INDEX IF NOT EXISTS idx_doses_status ON doses(status);

CREATE TABLE IF NOT EXISTS push_subscriptions (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	endpoint   TEXT NOT NULL UNIQUE,
	p256dh     TEXT NOT NULL,
	auth       TEXT NOT NULL,
	created_at TEXT NOT NULL DEFAULT (datetime('now'))
);
CREATE INDEX IF NOT EXISTS idx_push_user ON push_subscriptions(user_id);
`
