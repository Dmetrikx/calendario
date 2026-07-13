package repository

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"strings"

	_ "modernc.org/sqlite"
)

//go:embed sqlite/schema.sql
var schema string

// Open opens the SQLite database at the given path and applies the schema.
func Open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	// Enable WAL mode and foreign key support.
	if _, err = db.Exec(`PRAGMA journal_mode=WAL; PRAGMA foreign_keys=ON;`); err != nil {
		return nil, fmt.Errorf("db pragmas: %w", err)
	}

	return db, nil
}

// Migrate applies the embedded schema DDL and any incremental migrations.
func Migrate(db *sql.DB) error {
	if _, err := db.Exec(schema); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	// Additive migration pattern for existing databases. Schema.sql alone only
	// handles CREATE TABLE for fresh databases — a column added to an already-
	// provisioned table needs an idempotent ALTER TABLE here too.
	if _, err := db.Exec(`ALTER TABLE payments ADD COLUMN amount_type TEXT NOT NULL DEFAULT 'recurring'`); err != nil &&
		!strings.Contains(err.Error(), "duplicate column") {
		return fmt.Errorf("migrate amount_type: %w", err)
	}

	// The payment_logs.status CHECK constraint gained the 'autopay' value. A
	// CHECK constraint can't be altered in place, so rebuild the table when an
	// existing database still carries the old definition. Fresh databases are
	// created from schema.sql already, so this is a no-op for them.
	if err := migrateAutopayStatus(db); err != nil {
		return fmt.Errorf("migrate autopay status: %w", err)
	}

	return nil
}

// migrateAutopayStatus rebuilds payment_logs if its CHECK constraint predates
// the 'autopay' status. payment_logs is a leaf table (nothing references it),
// so dropping and recreating it is safe.
func migrateAutopayStatus(db *sql.DB) error {
	var ddl string
	err := db.QueryRow(`SELECT sql FROM sqlite_master WHERE type='table' AND name='payment_logs'`).Scan(&ddl)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil // no table yet; schema.sql will create the current version
		}
		return err
	}
	if strings.Contains(ddl, "autopay") {
		return nil // already up to date
	}

	// A table rebuild must run with foreign keys disabled (per the SQLite
	// ALTER TABLE docs) — the DROP/RENAME dance otherwise trips FK enforcement.
	// PRAGMA foreign_keys is connection-scoped and a no-op inside a transaction,
	// so pin one connection, toggle it there, and restore it before releasing.
	ctx := context.Background()
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close() //nolint:errcheck

	if _, err := conn.ExecContext(ctx, `PRAGMA foreign_keys=OFF`); err != nil {
		return err
	}
	defer conn.ExecContext(ctx, `PRAGMA foreign_keys=ON`) //nolint:errcheck

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck

	stmts := []string{
		`CREATE TABLE payment_logs_new (
			id                TEXT PRIMARY KEY,
			payment_id        TEXT NOT NULL REFERENCES payments(id) ON DELETE CASCADE,
			period_key        TEXT NOT NULL,
			due_date          DATE NOT NULL,
			status            TEXT NOT NULL CHECK (status IN ('paid','unpaid','autopay')) DEFAULT 'unpaid',
			amount_paid_cents INTEGER,
			paid_at           DATETIME,
			created_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at        DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			UNIQUE (payment_id, period_key)
		)`,
		`INSERT INTO payment_logs_new SELECT id, payment_id, period_key, due_date, status, amount_paid_cents, paid_at, created_at, updated_at FROM payment_logs`,
		`DROP TABLE payment_logs`,
		`ALTER TABLE payment_logs_new RENAME TO payment_logs`,
		`CREATE INDEX IF NOT EXISTS idx_payment_logs_payment_id ON payment_logs(payment_id)`,
	}
	for _, s := range stmts {
		if _, err := tx.Exec(s); err != nil {
			return err
		}
	}
	return tx.Commit()
}
