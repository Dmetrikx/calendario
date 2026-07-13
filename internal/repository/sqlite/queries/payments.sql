-- name: ListPayments :many
SELECT id, name, amount_cents, amount_type, category, frequency, anchor_date, notes, active, created_at, updated_at
FROM payments
ORDER BY name;

-- name: GetPayment :one
SELECT id, name, amount_cents, amount_type, category, frequency, anchor_date, notes, active, created_at, updated_at
FROM payments
WHERE id = ?;

-- name: CreatePayment :exec
INSERT INTO payments (id, name, amount_cents, amount_type, category, frequency, anchor_date, notes, active, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpdatePayment :exec
UPDATE payments
SET name = ?, amount_cents = ?, amount_type = ?, category = ?, frequency = ?, anchor_date = ?, notes = ?, active = ?, updated_at = ?
WHERE id = ?;

-- name: DeletePayment :exec
DELETE FROM payments WHERE id = ?;
