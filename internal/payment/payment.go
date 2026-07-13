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
	// StatusAutopay marks a period as handled automatically (on autopay).
	// It counts as "handled" like paid but is tracked distinctly.
	StatusAutopay LogStatus = "autopay"
)

// AmountType describes how a payment's amount should be interpreted.
type AmountType string

const (
	// AmountTypeRecurring is a fixed recurring amount (amount_cents > 0).
	AmountTypeRecurring AmountType = "recurring"
	// AmountTypeStatement is a variable "last statement balance" the user
	// updates over time (amount_cents holds the most recent balance).
	AmountTypeStatement AmountType = "statement"
	// AmountTypeNone is a scheduled payment with no known amount — its value
	// is just knowing it's coming up (amount_cents is 0).
	AmountTypeNone AmountType = "none"
)

func (a AmountType) Valid() bool {
	switch a {
	case AmountTypeRecurring, AmountTypeStatement, AmountTypeNone:
		return true
	}
	return false
}

type Payment struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	AmountCents int64      `json:"amount_cents"`
	AmountType  AmountType `json:"amount_type"`
	Category    string     `json:"category"`
	Frequency   Frequency  `json:"frequency"`
	AnchorDate  time.Time  `json:"anchor_date"`
	Notes       string     `json:"notes"`
	Active      bool       `json:"active"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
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
