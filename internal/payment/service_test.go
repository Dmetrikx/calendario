package payment

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakeRepo struct {
	payments map[string]*Payment
	logs     map[string]*PaymentLog // keyed by paymentID+"|"+periodKey
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{payments: make(map[string]*Payment), logs: make(map[string]*PaymentLog)}
}

func logKey(paymentID, periodKey string) string { return paymentID + "|" + periodKey }

func (r *fakeRepo) List(ctx context.Context) ([]*Payment, error) {
	out := make([]*Payment, 0, len(r.payments))
	for _, p := range r.payments {
		out = append(out, p)
	}
	return out, nil
}

func (r *fakeRepo) Get(ctx context.Context, id string) (*Payment, error) {
	p, ok := r.payments[id]
	if !ok {
		return nil, errors.New("not found")
	}
	return p, nil
}

func (r *fakeRepo) Create(ctx context.Context, p *Payment) error {
	r.payments[p.ID] = p
	return nil
}

func (r *fakeRepo) Update(ctx context.Context, p *Payment) error {
	r.payments[p.ID] = p
	return nil
}

func (r *fakeRepo) Delete(ctx context.Context, id string) error {
	delete(r.payments, id)
	return nil
}

func (r *fakeRepo) GetLog(ctx context.Context, paymentID, periodKey string) (*PaymentLog, error) {
	l, ok := r.logs[logKey(paymentID, periodKey)]
	if !ok {
		return nil, ErrLogNotFound
	}
	return l, nil
}

func (r *fakeRepo) UpsertLog(ctx context.Context, log *PaymentLog) error {
	k := logKey(log.PaymentID, log.PeriodKey)
	if existing, ok := r.logs[k]; ok {
		log.ID = existing.ID
		log.CreatedAt = existing.CreatedAt
	}
	r.logs[k] = log
	return nil
}

func (r *fakeRepo) ListLogs(ctx context.Context, paymentID string) ([]*PaymentLog, error) {
	var out []*PaymentLog
	for _, l := range r.logs {
		if l.PaymentID == paymentID {
			out = append(out, l)
		}
	}
	return out, nil
}

func newTestService(repo Repository, now time.Time) *Service {
	svc := NewService(repo)
	svc.now = func() time.Time { return now }
	return svc
}

func TestCreate_Validation(t *testing.T) {
	svc := newTestService(newFakeRepo(), d("2026-07-01"))
	cases := []struct {
		name       string
		amount     int64
		amountType AmountType
		category   string
		freq       Frequency
	}{
		{"", 1000, AmountTypeRecurring, "Credit Card", FrequencyMonthly},
		{"Visa", 0, AmountTypeRecurring, "Credit Card", FrequencyMonthly},
		{"Visa", 1000, AmountTypeRecurring, "", FrequencyMonthly},
		{"Visa", 1000, AmountTypeRecurring, "Credit Card", "daily"},
		{"Visa", 1000, "bogus", "Credit Card", FrequencyMonthly},
		{"Visa", -100, AmountTypeStatement, "Credit Card", FrequencyMonthly},
	}
	for _, c := range cases {
		if _, err := svc.Create(context.Background(), c.name, c.amount, c.amountType, c.category, c.freq, d("2026-01-01"), ""); err == nil {
			t.Errorf("expected validation error for %+v, got nil", c)
		}
	}
}

func TestCreate_NonRecurringAmountTypes(t *testing.T) {
	svc := newTestService(newFakeRepo(), d("2026-07-01"))

	// A "none" (scheduled-only) payment ignores any amount and stores 0.
	none, err := svc.Create(context.Background(), "IRS Estimated Tax", 999, AmountTypeNone, "Taxes", FrequencyQuarterly, d("2026-01-15"), "")
	if err != nil {
		t.Fatalf("none-type create: %v", err)
	}
	if none.AmountCents != 0 || none.AmountType != AmountTypeNone {
		t.Errorf("expected zeroed none-type amount, got %d/%s", none.AmountCents, none.AmountType)
	}

	// A statement-balance payment keeps its amount and may be zero.
	stmt, err := svc.Create(context.Background(), "Amex", 0, AmountTypeStatement, "Credit Card", FrequencyMonthly, d("2026-01-15"), "")
	if err != nil {
		t.Fatalf("statement-type create: %v", err)
	}
	if stmt.AmountType != AmountTypeStatement {
		t.Errorf("expected statement amount type, got %s", stmt.AmountType)
	}
}

func TestCreate_Success(t *testing.T) {
	svc := newTestService(newFakeRepo(), d("2026-07-01"))
	got, err := svc.Create(context.Background(), "Visa", 5000, AmountTypeRecurring, "Credit Card", FrequencyMonthly, d("2026-01-15"), "autopay")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.ID == "" {
		t.Error("expected generated ID")
	}
	if !got.Active {
		t.Error("expected new payment to be active")
	}
}

func TestList_ImplicitUnpaidWithoutLog(t *testing.T) {
	repo := newFakeRepo()
	svc := newTestService(repo, d("2026-07-15"))
	created, err := svc.Create(context.Background(), "Visa", 5000, AmountTypeRecurring, "Credit Card", FrequencyMonthly, d("2026-01-15"), "")
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	list, err := svc.List(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 payment, got %d", len(list))
	}
	if list[0].ID != created.ID {
		t.Fatalf("unexpected payment in list")
	}
	if list[0].CurrentStatus != StatusUnpaid {
		t.Errorf("CurrentStatus = %q, want unpaid", list[0].CurrentStatus)
	}
	if list[0].CurrentPeriodKey != "2026-07" {
		t.Errorf("CurrentPeriodKey = %q, want 2026-07", list[0].CurrentPeriodKey)
	}
}

func TestMarkPaid_ThenListReflectsPaid(t *testing.T) {
	repo := newFakeRepo()
	svc := newTestService(repo, d("2026-07-15"))
	created, err := svc.Create(context.Background(), "Visa", 5000, AmountTypeRecurring, "Credit Card", FrequencyMonthly, d("2026-01-15"), "")
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	log, err := svc.MarkPaid(context.Background(), created.ID, "2026-07", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if log.Status != StatusPaid {
		t.Errorf("Status = %q, want paid", log.Status)
	}
	if log.AmountPaidCents == nil || *log.AmountPaidCents != 5000 {
		t.Errorf("AmountPaidCents = %v, want 5000", log.AmountPaidCents)
	}

	list, err := svc.List(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if list[0].CurrentStatus != StatusPaid {
		t.Errorf("CurrentStatus = %q, want paid", list[0].CurrentStatus)
	}
}

func TestMarkPaid_ThenMarkUnpaid(t *testing.T) {
	repo := newFakeRepo()
	svc := newTestService(repo, d("2026-07-15"))
	created, _ := svc.Create(context.Background(), "Visa", 5000, AmountTypeRecurring, "Credit Card", FrequencyMonthly, d("2026-01-15"), "")

	if _, err := svc.MarkPaid(context.Background(), created.ID, "2026-07", nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	log, err := svc.MarkUnpaid(context.Background(), created.ID, "2026-07")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if log.Status != StatusUnpaid {
		t.Errorf("Status = %q, want unpaid", log.Status)
	}
}

func TestMarkAutopay_ThenListReflectsAutopay(t *testing.T) {
	repo := newFakeRepo()
	svc := newTestService(repo, d("2026-07-15"))
	created, err := svc.Create(context.Background(), "Visa", 5000, AmountTypeRecurring, "Credit Card", FrequencyMonthly, d("2026-01-15"), "")
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	log, err := svc.MarkAutopay(context.Background(), created.ID, "2026-07", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if log.Status != StatusAutopay {
		t.Errorf("Status = %q, want autopay", log.Status)
	}
	if log.AmountPaidCents == nil || *log.AmountPaidCents != 5000 {
		t.Errorf("AmountPaidCents = %v, want 5000", log.AmountPaidCents)
	}

	list, err := svc.List(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if list[0].CurrentStatus != StatusAutopay {
		t.Errorf("CurrentStatus = %q, want autopay", list[0].CurrentStatus)
	}

	// Autopay can be toggled back off.
	if _, err := svc.MarkUnpaid(context.Background(), created.ID, "2026-07"); err != nil {
		t.Fatalf("mark unpaid: %v", err)
	}
	list, _ = svc.List(context.Background())
	if list[0].CurrentStatus != StatusUnpaid {
		t.Errorf("CurrentStatus = %q, want unpaid after toggle off", list[0].CurrentStatus)
	}
}

func TestMarkPaid_RejectsBogusPeriodKey(t *testing.T) {
	repo := newFakeRepo()
	svc := newTestService(repo, d("2026-07-15"))
	created, _ := svc.Create(context.Background(), "Visa", 5000, AmountTypeRecurring, "Credit Card", FrequencyMonthly, d("2026-01-15"), "")

	if _, err := svc.MarkPaid(context.Background(), created.ID, "not-a-period", nil); err == nil {
		t.Fatal("expected error for bogus period key, got nil")
	}
	// Well-formed but never-occurring period for this payment (weekly key on a monthly payment).
	if _, err := svc.MarkPaid(context.Background(), created.ID, "2026-07-04", nil); err == nil {
		t.Fatal("expected error for mismatched period key, got nil")
	}
}

func TestHistory_MergesLogsWithSyntheticUnpaidPeriods(t *testing.T) {
	repo := newFakeRepo()
	svc := newTestService(repo, d("2026-03-15"))
	created, _ := svc.Create(context.Background(), "Visa", 5000, AmountTypeRecurring, "Credit Card", FrequencyMonthly, d("2026-01-15"), "")

	if _, err := svc.MarkPaid(context.Background(), created.ID, "2026-02", nil); err != nil {
		t.Fatalf("setup: %v", err)
	}

	history, err := svc.History(context.Background(), created.ID, 3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(history) != 3 {
		t.Fatalf("expected 3 periods, got %d", len(history))
	}
	// Most recent first: Mar, Feb, Jan.
	if history[0].PeriodKey != "2026-03" || history[0].Status != StatusUnpaid {
		t.Errorf("history[0] = %+v, want unpaid 2026-03", history[0])
	}
	if history[1].PeriodKey != "2026-02" || history[1].Status != StatusPaid {
		t.Errorf("history[1] = %+v, want paid 2026-02", history[1])
	}
	if history[2].PeriodKey != "2026-01" || history[2].Status != StatusUnpaid {
		t.Errorf("history[2] = %+v, want unpaid 2026-01", history[2])
	}
}
