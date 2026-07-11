export type Frequency = 'weekly' | 'biweekly' | 'monthly' | 'quarterly' | 'annual'

export type LogStatus = 'paid' | 'unpaid'

export interface Payment {
  id: string
  name: string
  amount_cents: number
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
