package repository

import (
	"context"

	"github.com/dmetrikx/calendario/internal/payment"
)

// PaymentRepository defines persistence operations for payments and their
// per-period status logs.
type PaymentRepository interface {
	List(ctx context.Context) ([]*payment.Payment, error)
	Get(ctx context.Context, id string) (*payment.Payment, error)
	Create(ctx context.Context, p *payment.Payment) error
	Update(ctx context.Context, p *payment.Payment) error
	Delete(ctx context.Context, id string) error

	GetLog(ctx context.Context, paymentID, periodKey string) (*payment.PaymentLog, error)
	UpsertLog(ctx context.Context, log *payment.PaymentLog) error
	ListLogs(ctx context.Context, paymentID string) ([]*payment.PaymentLog, error)
}
