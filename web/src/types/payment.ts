export type Frequency = 'weekly' | 'biweekly' | 'monthly' | 'quarterly' | 'annual'

// A period's status:
//  - paid:    manually marked paid
//  - unpaid:  not yet handled
//  - autopay: handled automatically (on autopay) — counts as handled
export type LogStatus = 'paid' | 'unpaid' | 'autopay'

// How a payment's amount should be interpreted.
//  - recurring: a fixed recurring amount
//  - statement: a variable "last statement balance" you update over time
//  - none:      scheduled only, no known amount (value is just knowing it's coming)
export type AmountType = 'recurring' | 'statement' | 'none'

export interface Payment {
  id: string
  name: string
  amount_cents: number
  amount_type: AmountType
  category: string
  frequency: Frequency
  anchor_date: string
  notes: string
  active: boolean
  created_at: string
  updated_at: string
}

export interface PaymentWithStatus extends Payment {
  current_period_key: string
  current_due_date: string
  current_status: LogStatus
  next_due_date: string
}

export interface PaymentLog {
  id: string
  payment_id: string
  period_key: string
  due_date: string
  status: LogStatus
  amount_paid_cents: number | null
  paid_at: string | null
  created_at: string
  updated_at: string
}

export const AMOUNT_TYPES: { value: AmountType; label: string; hint: string }[] = [
  { value: 'recurring', label: 'Recurring amount', hint: 'A fixed amount every period' },
  { value: 'statement', label: 'Statement balance', hint: 'A balance you update each statement' },
  { value: 'none', label: 'Scheduled only', hint: "No amount yet — just know it's coming" },
]

export const FREQUENCIES: { value: Frequency; label: string }[] = [
  { value: 'weekly', label: 'Weekly' },
  { value: 'biweekly', label: 'Biweekly' },
  { value: 'monthly', label: 'Monthly' },
  { value: 'quarterly', label: 'Quarterly' },
  { value: 'annual', label: 'Annual' },
]

export const CATEGORY_SUGGESTIONS = [
  'Credit Card',
  'Car Payment',
  'Student Loan',
  'Subscription',
  'Insurance',
  'Rent/Mortgage',
  'Utilities',
  'Other',
]
