-- name: GetPaymentLog :one
SELECT id, payment_id, period_key, due_date, status, amount_paid_cents, paid_at, created_at, updated_at
FROM payment_logs
WHERE payment_id = ? AND period_key = ?;

-- name: ListPaymentLogs :many
SELECT id, payment_id, period_key, due_date, status, amount_paid_cents, paid_at, created_at, updated_at
FROM payment_logs
WHERE payment_id = ?
ORDER BY due_date DESC;

-- name: UpsertPaymentLog :exec
INSERT INTO payment_logs (id, payment_id, period_key, due_date, status, amount_paid_cents, paid_at, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(payment_id, period_key) DO UPDATE SET
    status = excluded.status,
    amount_paid_cents = excluded.amount_paid_cents,
    paid_at = excluded.paid_at,
    updated_at = excluded.updated_at;
