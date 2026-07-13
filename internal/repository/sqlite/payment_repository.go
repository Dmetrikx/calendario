package sqlitedb

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/dmetrikx/calendario/internal/payment"
)

// SQLitePaymentRepository implements repository.PaymentRepository using sqlc Queries.
type SQLitePaymentRepository struct {
	q  *Queries
	db *sql.DB
}

func NewPaymentRepository(db *sql.DB) *SQLitePaymentRepository {
	return &SQLitePaymentRepository{q: New(db), db: db}
}

func (r *SQLitePaymentRepository) List(ctx context.Context) ([]*payment.Payment, error) {
	rows, err := r.q.ListPayments(ctx)
	if err != nil {
		return nil, fmt.Errorf("list payments: %w", err)
	}
	out := make([]*payment.Payment, 0, len(rows))
	for _, row := range rows {
		out = append(out, paymentFromRow(row))
	}
	return out, nil
}

func (r *SQLitePaymentRepository) Get(ctx context.Context, id string) (*payment.Payment, error) {
	row, err := r.q.GetPayment(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get payment %s: %w", id, err)
	}
	return paymentFromRow(row), nil
}

func (r *SQLitePaymentRepository) Create(ctx context.Context, p *payment.Payment) error {
	err := r.q.CreatePayment(ctx, CreatePaymentParams{
		ID:          p.ID,
		Name:        p.Name,
		AmountCents: p.AmountCents,
		AmountType:  string(p.AmountType),
		Category:    p.Category,
		Frequency:   string(p.Frequency),
		AnchorDate:  p.AnchorDate,
		Notes:       p.Notes,
		Active:      boolToInt(p.Active),
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	})
	if err != nil {
		return fmt.Errorf("create payment: %w", err)
	}
	return nil
}

func (r *SQLitePaymentRepository) Update(ctx context.Context, p *payment.Payment) error {
	err := r.q.UpdatePayment(ctx, UpdatePaymentParams{
		Name:        p.Name,
		AmountCents: p.AmountCents,
		AmountType:  string(p.AmountType),
		Category:    p.Category,
		Frequency:   string(p.Frequency),
		AnchorDate:  p.AnchorDate,
		Notes:       p.Notes,
		Active:      boolToInt(p.Active),
		UpdatedAt:   p.UpdatedAt,
		ID:          p.ID,
	})
	if err != nil {
		return fmt.Errorf("update payment: %w", err)
	}
	return nil
}

func (r *SQLitePaymentRepository) Delete(ctx context.Context, id string) error {
	if err := r.q.DeletePayment(ctx, id); err != nil {
		return fmt.Errorf("delete payment: %w", err)
	}
	return nil
}

func (r *SQLitePaymentRepository) GetLog(ctx context.Context, paymentID, periodKey string) (*payment.PaymentLog, error) {
	row, err := r.q.GetPaymentLog(ctx, GetPaymentLogParams{PaymentID: paymentID, PeriodKey: periodKey})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, payment.ErrLogNotFound
		}
		return nil, fmt.Errorf("get payment log: %w", err)
	}
	return logFromRow(row), nil
}

func (r *SQLitePaymentRepository) UpsertLog(ctx context.Context, log *payment.PaymentLog) error {
	err := r.q.UpsertPaymentLog(ctx, UpsertPaymentLogParams{
		ID:              log.ID,
		PaymentID:       log.PaymentID,
		PeriodKey:       log.PeriodKey,
		DueDate:         log.DueDate,
		Status:          string(log.Status),
		AmountPaidCents: int64PtrToNull(log.AmountPaidCents),
		PaidAt:          timePtrToNull(log.PaidAt),
		CreatedAt:       log.CreatedAt,
		UpdatedAt:       log.UpdatedAt,
	})
	if err != nil {
		return fmt.Errorf("upsert payment log: %w", err)
	}
	return nil
}

func (r *SQLitePaymentRepository) ListLogs(ctx context.Context, paymentID string) ([]*payment.PaymentLog, error) {
	rows, err := r.q.ListPaymentLogs(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("list payment logs: %w", err)
	}
	out := make([]*payment.PaymentLog, 0, len(rows))
	for _, row := range rows {
		out = append(out, logFromRow(row))
	}
	return out, nil
}

// ── Helpers ──────────────────────────────────────────────────────────────────

func paymentFromRow(row Payment) *payment.Payment {
	return &payment.Payment{
		ID:          row.ID,
		Name:        row.Name,
		AmountCents: row.AmountCents,
		AmountType:  payment.AmountType(row.AmountType),
		Category:    row.Category,
		Frequency:   payment.Frequency(row.Frequency),
		AnchorDate:  row.AnchorDate,
		Notes:       row.Notes,
		Active:      row.Active != 0,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}
}

func logFromRow(row PaymentLog) *payment.PaymentLog {
	return &payment.PaymentLog{
		ID:              row.ID,
		PaymentID:       row.PaymentID,
		PeriodKey:       row.PeriodKey,
		DueDate:         row.DueDate,
		Status:          payment.LogStatus(row.Status),
		AmountPaidCents: nullToInt64Ptr(row.AmountPaidCents),
		PaidAt:          nullToTimePtr(row.PaidAt),
		CreatedAt:       row.CreatedAt,
		UpdatedAt:       row.UpdatedAt,
	}
}

func boolToInt(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

func int64PtrToNull(v *int64) sql.NullInt64 {
	if v == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: *v, Valid: true}
}

func nullToInt64Ptr(v sql.NullInt64) *int64 {
	if !v.Valid {
		return nil
	}
	val := v.Int64
	return &val
}

func timePtrToNull(t *time.Time) sql.NullTime {
	if t == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: *t, Valid: true}
}

func nullToTimePtr(v sql.NullTime) *time.Time {
	if !v.Valid {
		return nil
	}
	val := v.Time
	return &val
}
