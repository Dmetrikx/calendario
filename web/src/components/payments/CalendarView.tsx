import { useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import type { PaymentWithStatus } from '@/types/payment'
import { occurrencesInRange, periodKey, toISODate } from '@/lib/frequency'
import { formatCents, formatPaymentAmount } from '@/lib/money'
import styles from './CalendarView.module.css'

const WEEKDAYS = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat']
const MONTHS = [
  'January', 'February', 'March', 'April', 'May', 'June',
  'July', 'August', 'September', 'October', 'November', 'December',
]

type Occurrence = { payment: PaymentWithStatus; status: 'paid' | 'unpaid' | 'autopay' | 'scheduled' }

interface Props {
  payments: PaymentWithStatus[]
}

export default function CalendarView({ payments }: Props) {
  const navigate = useNavigate()
  const [view, setView] = useState(() => {
    const now = new Date()
    return new Date(now.getFullYear(), now.getMonth(), 1)
  })

  const year = view.getFullYear()
  const month = view.getMonth()

  // Visible grid: from the Sunday on/before the 1st, filling whole weeks.
  const { cells, byDate } = useMemo(() => {
    const firstOfMonth = new Date(year, month, 1)
    const start = new Date(year, month, 1 - firstOfMonth.getDay())
    const daysInMonth = new Date(year, month + 1, 0).getDate()
    const weeks = Math.ceil((firstOfMonth.getDay() + daysInMonth) / 7)
    const totalCells = weeks * 7

    const cells: Date[] = []
    for (let i = 0; i < totalCells; i++) {
      cells.push(new Date(start.getFullYear(), start.getMonth(), start.getDate() + i))
    }
    const rangeEnd = cells[cells.length - 1]

    const byDate = new Map<string, Occurrence[]>()
    for (const p of payments) {
      for (const occ of occurrencesInRange(p.anchor_date, p.frequency, start, rangeEnd)) {
        const key = periodKey(p.frequency, occ)
        let status: Occurrence['status'] = 'scheduled'
        if (key === p.current_period_key) status = p.current_status
        const iso = toISODate(occ)
        const list = byDate.get(iso) ?? []
        list.push({ payment: p, status })
        byDate.set(iso, list)
      }
    }
    return { cells, byDate }
  }, [payments, year, month])

  const today = new Date()
  const todayISO = toISODate(today)
  const monthTotal = useMemo(() => {
    let cents = 0
    for (const cell of cells) {
      if (cell.getMonth() !== month) continue
      for (const occ of byDate.get(toISODate(cell)) ?? []) cents += occ.payment.amount_cents
    }
    return cents
  }, [cells, byDate, month])

  const shiftMonth = (delta: number) => setView(new Date(year, month + delta, 1))
  const goToday = () => setView(new Date(today.getFullYear(), today.getMonth(), 1))

  return (
    <div>
      <div className={styles.toolbar}>
        <div className={styles.nav}>
          <button type="button" className={styles.navBtn} onClick={() => shiftMonth(-1)} aria-label="Previous month">‹</button>
          <button type="button" className={styles.navBtn} onClick={() => shiftMonth(1)} aria-label="Next month">›</button>
          <h2 className={styles.monthLabel}>{MONTHS[month]} {year}</h2>
          <button type="button" className={styles.todayBtn} onClick={goToday}>Today</button>
        </div>
        <span className={styles.total}>{formatCents(monthTotal)} due this month</span>
      </div>

      <div className={styles.calendar}>
        <div className={styles.weekdays}>
          {WEEKDAYS.map(w => <span key={w} className={styles.weekday}>{w}</span>)}
        </div>
        <div className={styles.grid}>
          {cells.map(cell => {
            const iso = toISODate(cell)
            const inMonth = cell.getMonth() === month
            const occ = byDate.get(iso) ?? []
            return (
              <div
                key={iso}
                className={`${styles.day} ${inMonth ? '' : styles.dayOutside} ${iso === todayISO ? styles.dayToday : ''}`}
              >
                <span className={styles.dayNum}>{cell.getDate()}</span>
                <div className={styles.events}>
                  {occ.map((o, i) => (
                    <button
                      key={`${o.payment.id}-${i}`}
                      type="button"
                      className={`${styles.event} ${styles[`event_${o.status}`]}`}
                      title={`${o.payment.name} · ${formatPaymentAmount(o.payment.amount_cents, o.payment.amount_type)} · ${o.status}`}
                      onClick={() => navigate(`/payments/${o.payment.id}`)}
                    >
                      <span className={styles.eventName}>{o.payment.name}</span>
                      <span className={styles.eventAmount}>
                        {formatPaymentAmount(o.payment.amount_cents, o.payment.amount_type)}
                      </span>
                    </button>
                  ))}
                </div>
              </div>
            )
          })}
        </div>
      </div>

      <div className={styles.legend}>
        <span className={styles.legendItem}><span className={`${styles.dot} ${styles.event_paid}`} /> Paid</span>
        <span className={styles.legendItem}><span className={`${styles.dot} ${styles.event_autopay}`} /> Autopay</span>
        <span className={styles.legendItem}><span className={`${styles.dot} ${styles.event_unpaid}`} /> Due (current period)</span>
        <span className={styles.legendItem}><span className={`${styles.dot} ${styles.event_scheduled}`} /> Scheduled</span>
      </div>
    </div>
  )
}
