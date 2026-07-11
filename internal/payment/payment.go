package payment

import "time"

type Frequency string

const (
	FrequencyWeekly    Frequency = "weekly"
	FrequencyBiweekly  Frequency = "biweekly"
	FrequencyMonthly   Frequency = "monthly"
	FrequencyQuarterly Frequency = "quarterly"
	FrequencyAnnual    Frequency = "annual"
)

func (f Frequency) Valid() bool {
	switch f {
	case FrequencyWeekly, FrequencyBiweekly, FrequencyMonthly, FrequencyQuarterly, FrequencyAnnual:
		return true
	}
	return false
}

type LogStatus string

const (
	StatusPaid   LogStatus = "paid"
	StatusUnpaid LogStatus = "unpaid"
)

type Payment struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	AmountCents int64     `json:"amount_cents"`
	Category    string    `json:"category"`
	Frequency   Frequency `json:"frequency"`
	AnchorDate  time.Time `json:"anchor_date"`
	Notes       string    `json:"notes"`
	Active      bool      `json:"active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type PaymentLog struct {
	ID              string     `json:"id"`
	PaymentID       string     `json:"payment_id"`
	PeriodKey       string     `json:"period_key"`
	DueDate         time.Time  `json:"due_date"`
	Status          LogStatus  `json:"status"`
	AmountPaidCents *int64     `json:"amount_paid_cents,omitempty"`
	PaidAt          *time.Time `json:"paid_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// PaymentWithStatus enriches a Payment with computed current/next period
// info so clients don't have to reimplement frequency math.
type PaymentWithStatus struct {
	*Payment
	CurrentPeriodKey string    `json:"current_period_key"`
	CurrentDueDate   time.Time `json:"current_due_date"`
	CurrentStatus    LogStatus `json:"current_status"`
	NextDueDate      time.Time `json:"next_due_date"`
}
