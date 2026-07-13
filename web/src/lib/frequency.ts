import type { Frequency } from '@/types/payment'

// Client-side port of internal/payment/frequency.go. Works purely on local
// year/month/day components so it stays free of timezone drift. `anchor` may be
// a full RFC3339 timestamp or a 'YYYY-MM-DD' string — only the date part is used.

export function parseDateOnly(value: string): Date {
  const [y, m, d] = value.slice(0, 10).split('-').map(Number)
  return new Date(y, m - 1, d)
}

export function toISODate(d: Date): string {
  const y = d.getFullYear()
  const mo = String(d.getMonth() + 1).padStart(2, '0')
  const da = String(d.getDate()).padStart(2, '0')
  return `${y}-${mo}-${da}`
}

function daysInMonth(year: number, month0: number): number {
  return new Date(year, month0 + 1, 0).getDate()
}

// Mirrors addMonthsClamped: keep the anchor's day-of-month, clamping to the
// target month's last day when it's shorter. anchorDay must be the *original*
// anchor day, never a previously clamped value.
function addMonthsClamped(t: Date, months: number, anchorDay: number): Date {
  const targetMonthIndex = t.getMonth() + months
  const year = t.getFullYear() + Math.floor(targetMonthIndex / 12)
  const month0 = ((targetMonthIndex % 12) + 12) % 12
  const day = Math.min(anchorDay, daysInMonth(year, month0))
  return new Date(year, month0, day)
}

function stepForward(t: Date, freq: Frequency, anchorDay: number): Date {
  switch (freq) {
    case 'weekly':
      return new Date(t.getFullYear(), t.getMonth(), t.getDate() + 7)
    case 'biweekly':
      return new Date(t.getFullYear(), t.getMonth(), t.getDate() + 14)
    case 'monthly':
      return addMonthsClamped(t, 1, anchorDay)
    case 'quarterly':
      return addMonthsClamped(t, 3, anchorDay)
    case 'annual':
      return addMonthsClamped(t, 12, anchorDay)
  }
}

// Every occurrence in [from, to] inclusive.
export function occurrencesInRange(anchorValue: string, freq: Frequency, from: Date, to: Date): Date[] {
  const anchor = parseDateOnly(anchorValue)
  const anchorDay = anchor.getDate()

  let occ = anchor
  while (occ < from) occ = stepForward(occ, freq, anchorDay)

  const out: Date[] = []
  // Guard against pathological loops (e.g. very wide ranges).
  while (occ <= to && out.length < 400) {
    out.push(occ)
    occ = stepForward(occ, freq, anchorDay)
  }
  return out
}

// Canonical period identifier for a due date — matches PeriodKey in Go.
export function periodKey(freq: Frequency, dueDate: Date): string {
  const y = dueDate.getFullYear()
  const iso = toISODate(dueDate)
  switch (freq) {
    case 'monthly':
      return iso.slice(0, 7)
    case 'quarterly':
      return `${y}-Q${Math.floor(dueDate.getMonth() / 3) + 1}`
    case 'annual':
      return String(y)
    default:
      return iso
  }
}
