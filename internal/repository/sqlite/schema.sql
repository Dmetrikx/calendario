CREATE TABLE IF NOT EXISTS payments (
    id           TEXT PRIMARY KEY,
    name         TEXT NOT NULL,
    amount_cents INTEGER NOT NULL,
    amount_type  TEXT NOT NULL DEFAULT 'recurring' CHECK (amount_type IN ('recurring','statement','none')),
    category     TEXT NOT NULL,
    frequency    TEXT NOT NULL CHECK (frequency IN ('weekly','biweekly','monthly','quarterly','annual')),
    anchor_date  DATE NOT NULL,
    notes        TEXT NOT NULL DEFAULT '',
    active       INTEGER NOT NULL DEFAULT 1 CHECK (active IN (0,1)),
    created_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS payment_logs (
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
);
CREATE INDEX IF NOT EXISTS idx_payment_logs_payment_id ON payment_logs(payment_id);

CREATE TABLE IF NOT EXISTS sessions (
    id         TEXT PRIMARY KEY,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    expires_at DATETIME NOT NULL
);
