package payment

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// ErrLogNotFound is returned by Repository.GetLog when no log row exists
// for a given payment/period — absence means implicit "unpaid".
var ErrLogNotFound = errors.New("payment log not found")

// Repository is the persistence interface the service depends on.
type Repository interface {
	List(ctx context.Context) ([]*Payment, error)
	Get(ctx context.Context, id string) (*Payment, error)
	Create(ctx context.Context, p *Payment) error
	Update(ctx context.Context, p *Payment) error
	Delete(ctx context.Context, id string) error

	GetLog(ctx context.Context, paymentID, periodKey string) (*PaymentLog, error)
	UpsertLog(ctx context.Context, log *PaymentLog) error
	ListLogs(ctx context.Context, paymentID string) ([]*PaymentLog, error)
}

// Service handles payment business logic.
type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo, now: func() time.Time { return time.Now().UTC() }}
}

func (s *Service) List(ctx context.Context) ([]*PaymentWithStatus, error) {
	payments, err := s.repo.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list payments: %w", err)
	}
	out := make([]*PaymentWithStatus, 0, len(payments))
	for _, p := range payments {
		ws, err := s.withStatus(ctx, p)
		if err != nil {
			return nil, err
		}
		out = append(out, ws)
	}
	return out, nil
}

func (s *Service) withStatus(ctx context.Context, p *Payment) (*PaymentWithStatus, error) {
	now := s.now()
	current := CurrentOccurrence(p.AnchorDate, p.Frequency, now)
	periodKey := PeriodKey(p.Frequency, current)

	status := StatusUnpaid
	log, err := s.repo.GetLog(ctx, p.ID, periodKey)
	if err != nil && !errors.Is(err, ErrLogNotFound) {
		return nil, fmt.Errorf("get payment log: %w", err)
	}
	if log != nil {
		status = log.Status
	}

	return &PaymentWithStatus{
		Payment:          p,
		CurrentPeriodKey: periodKey,
		CurrentDueDate:   current,
		CurrentStatus:    status,
		NextDueDate:      NextOccurrence(p.AnchorDate, p.Frequency, now),
	}, nil
}

func (s *Service) Get(ctx context.Context, id string) (*Payment, error) {
	p, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get payment: %w", err)
	}
	return p, nil
}

func (s *Service) Create(ctx context.Context, name string, amountCents int64, amountType AmountType, category string, freq Frequency, anchorDate time.Time, notes string) (*Payment, error) {
	if err := validatePayment(name, amountCents, amountType, category, freq); err != nil {
		return nil, err
	}
	if amountType == AmountTypeNone {
		amountCents = 0
	}
	now := s.now()
	p := &Payment{
		ID:          uuid.NewString(),
		Name:        name,
		AmountCents: amountCents,
		AmountType:  amountType,
		Category:    category,
		Frequency:   freq,
		AnchorDate:  normalize(anchorDate),
		Notes:       notes,
		Active:      true,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.repo.Create(ctx, p); err != nil {
		return nil, fmt.Errorf("create payment: %w", err)
	}
	return p, nil
}

func (s *Service) Update(ctx context.Context, id, name string, amountCents int64, amountType AmountType, category string, freq Frequency, anchorDate time.Time, notes string, active bool) (*Payment, error) {
	p, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get payment: %w", err)
	}
	if err := validatePayment(name, amountCents, amountType, category, freq); err != nil {
		return nil, err
	}
	if amountType == AmountTypeNone {
		amountCents = 0
	}
	p.Name = name
	p.AmountCents = amountCents
	p.AmountType = amountType
	p.Category = category
	p.Frequency = freq
	p.AnchorDate = normalize(anchorDate)
	p.Notes = notes
	p.Active = active
	p.UpdatedAt = s.now()
	if err := s.repo.Update(ctx, p); err != nil {
		return nil, fmt.Errorf("update payment: %w", err)
	}
	return p, nil
}

func (s *Service) Delete(ctx context.Context, id string) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete payment: %w", err)
	}
	return nil
}

func validatePayment(name string, amountCents int64, amountType AmountType, category string, freq Frequency) error {
	if name == "" {
		return fmt.Errorf("payment name is required")
	}
	if !amountType.Valid() {
		return fmt.Errorf("invalid amount type %q", amountType)
	}
	switch amountType {
	case AmountTypeRecurring:
		if amountCents <= 0 {
			return fmt.Errorf("amount must be positive for a recurring payment")
		}
	case AmountTypeStatement:
		if amountCents < 0 {
			return fmt.Errorf("statement balance cannot be negative")
		}
	}
	if category == "" {
		return fmt.Errorf("category is required")
	}
	if !freq.Valid() {
		return fmt.Errorf("invalid frequency %q", freq)
	}
	return nil
}

// MarkPaid upserts a "paid" log entry for the given period. periodKey must
// correspond to a real occurrence of the payment's frequency.
func (s *Service) MarkPaid(ctx context.Context, paymentID, periodKey string, amountPaidCents *int64) (*PaymentLog, error) {
	return s.markHandled(ctx, paymentID, periodKey, StatusPaid, amountPaidCents)
}

// MarkAutopay upserts an "autopay" log entry for the given period — the period
// is handled automatically rather than manually paid. periodKey must
// correspond to a real occurrence of the payment's frequency.
func (s *Service) MarkAutopay(ctx context.Context, paymentID, periodKey string, amountPaidCents *int64) (*PaymentLog, error) {
	return s.markHandled(ctx, paymentID, periodKey, StatusAutopay, amountPaidCents)
}

// markHandled upserts a log entry for a "handled" status (paid or autopay),
// recording the amount and a paid-at timestamp.
func (s *Service) markHandled(ctx context.Context, paymentID, periodKey string, status LogStatus, amountPaidCents *int64) (*PaymentLog, error) {
	p, err := s.repo.Get(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("get payment: %w", err)
	}
	dueDate, err := resolvePeriodDueDate(p, periodKey)
	if err != nil {
		return nil, err
	}
	now := s.now()
	amt := p.AmountCents
	if amountPaidCents != nil {
		amt = *amountPaidCents
	}
	if err := s.repo.UpsertLog(ctx, &PaymentLog{
		ID:              uuid.NewString(),
		PaymentID:       p.ID,
		PeriodKey:       periodKey,
		DueDate:         dueDate,
		Status:          status,
		AmountPaidCents: &amt,
		PaidAt:          &now,
		CreatedAt:       now,
		UpdatedAt:       now,
	}); err != nil {
		return nil, fmt.Errorf("mark %s: %w", status, err)
	}
	saved, err := s.repo.GetLog(ctx, p.ID, periodKey)
	if err != nil {
		return nil, fmt.Errorf("get payment log: %w", err)
	}
	return saved, nil
}

// MarkUnpaid upserts an "unpaid" log entry for the given period. periodKey
// must correspond to a real occurrence of the payment's frequency.
func (s *Service) MarkUnpaid(ctx context.Context, paymentID, periodKey string) (*PaymentLog, error) {
	p, err := s.repo.Get(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("get payment: %w", err)
	}
	dueDate, err := resolvePeriodDueDate(p, periodKey)
	if err != nil {
		return nil, err
	}
	now := s.now()
	if err := s.repo.UpsertLog(ctx, &PaymentLog{
		ID:        uuid.NewString(),
		PaymentID: p.ID,
		PeriodKey: periodKey,
		DueDate:   dueDate,
		Status:    StatusUnpaid,
		CreatedAt: now,
		UpdatedAt: now,
	}); err != nil {
		return nil, fmt.Errorf("mark unpaid: %w", err)
	}
	saved, err := s.repo.GetLog(ctx, p.ID, periodKey)
	if err != nil {
		return nil, fmt.Errorf("get payment log: %w", err)
	}
	return saved, nil
}

// History returns the last `periods` occurrences (most recent first),
// merging real log rows with synthetic unpaid entries for periods that have
// never been touched.
func (s *Service) History(ctx context.Context, paymentID string, periods int) ([]*PaymentLog, error) {
	if periods <= 0 {
		periods = 12
	}
	p, err := s.repo.Get(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("get payment: %w", err)
	}
	occurrences := LastOccurrences(p.AnchorDate, p.Frequency, s.now(), periods)

	existing, err := s.repo.ListLogs(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("list payment logs: %w", err)
	}
	byKey := make(map[string]*PaymentLog, len(existing))
	for _, l := range existing {
		byKey[l.PeriodKey] = l
	}

	out := make([]*PaymentLog, 0, len(occurrences))
	for _, occ := range occurrences {
		key := PeriodKey(p.Frequency, occ)
		if l, ok := byKey[key]; ok {
			out = append(out, l)
			continue
		}
		out = append(out, &PaymentLog{
			PaymentID: p.ID,
			PeriodKey: key,
			DueDate:   occ,
			Status:    StatusUnpaid,
		})
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out, nil
}

// resolvePeriodDueDate validates that periodKey is a real occurrence of p's
// frequency (rather than an arbitrary client-supplied string) and returns
// its due date.
func resolvePeriodDueDate(p *Payment, periodKey string) (time.Time, error) {
	approx, err := parsePeriodKeyApprox(p.Frequency, periodKey)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid period %q: %w", periodKey, err)
	}
	window := Occurrences(p.AnchorDate, p.Frequency, p.AnchorDate, approx.AddDate(1, 0, 0))
	for _, occ := range window {
		if PeriodKey(p.Frequency, occ) == periodKey {
			return occ, nil
		}
	}
	return time.Time{}, fmt.Errorf("period %q is not a valid occurrence for this payment", periodKey)
}

func parsePeriodKeyApprox(freq Frequency, key string) (time.Time, error) {
	switch freq {
	case FrequencyMonthly:
		return time.Parse("2006-01", key)
	case FrequencyQuarterly:
		var year, q int
		if _, err := fmt.Sscanf(key, "%d-Q%d", &year, &q); err != nil || q < 1 || q > 4 {
			return time.Time{}, fmt.Errorf("bad quarterly period key %q", key)
		}
		return time.Date(year, time.Month((q-1)*3+1), 1, 0, 0, 0, 0, time.UTC), nil
	case FrequencyAnnual:
		return time.Parse("2006", key)
	default: // weekly, biweekly
		return time.Parse("2006-01-02", key)
	}
}
