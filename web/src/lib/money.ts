import type { AmountType } from '@/types/payment'

export function formatCents(cents: number): string {
  return (cents / 100).toLocaleString('en-US', { style: 'currency', currency: 'USD' })
}

// formatPaymentAmount renders a payment's amount according to its type. A
// scheduled-only ("none") payment has no known amount, so we show a dash.
export function formatPaymentAmount(cents: number, type: AmountType): string {
  if (type === 'none') return '—'
  return formatCents(cents)
}

export function dollarsToCents(dollars: string): number {
  const parsed = Number.parseFloat(dollars)
  if (Number.isNaN(parsed)) return 0
  return Math.round(parsed * 100)
}
