import { useState } from 'react'
import { Link } from 'react-router-dom'
import { usePayments } from '@/hooks/usePayments'
import PaymentForm from '@/components/payments/PaymentForm'
import CalendarView from '@/components/payments/CalendarView'
import { formatCents } from '@/lib/money'
import { parseDateOnly } from '@/lib/frequency'
import styles from './PaymentsPage.module.css'

type ViewMode = 'list' | 'calendar'

export default function PaymentsPage() {
  const { payments, loading, error, createPayment, deletePayment, markPaid, markAutopay, markUnpaid } = usePayments()
  const [view, setView] = useState<ViewMode>(
    () => (localStorage.getItem('calendario:view') as ViewMode) || 'list'
  )

  const changeView = (next: ViewMode) => {
    setView(next)
    localStorage.setItem('calendario:view', next)
  }

  const dueDate = (iso: string) => {
    const d = parseDateOnly(iso)
    return {
      month: d.toLocaleDateString('en-US', { month: 'short' }).toUpperCase(),
      day: d.toLocaleDateString('en-US', { day: 'numeric' }),
      weekday: d.toLocaleDateString('en-US', { weekday: 'short' }),
    }
  }

  return (
    <div>
      <div className={styles.header}>
        <h1 className={styles.title}>Payments</h1>
        <div className={styles.viewToggle} role="tablist" aria-label="View mode">
          <button
            type="button"
            role="tab"
            aria-selected={view === 'list'}
            className={`${styles.viewBtn} ${view === 'list' ? styles.viewBtnActive : ''}`}
            onClick={() => changeView('list')}
          >
            List
          </button>
          <button
            type="button"
            role="tab"
            aria-selected={view === 'calendar'}
            className={`${styles.viewBtn} ${view === 'calendar' ? styles.viewBtnActive : ''}`}
            onClick={() => changeView('calendar')}
          >
            Calendar
          </button>
        </div>
      </div>

      {view === 'list' && <PaymentForm submitLabel="Add Payment" onSubmit={createPayment} />}

      {error && <p className={styles.error}>{error}</p>}
      {loading && <p className={styles.muted}>Loading…</p>}

      {view === 'calendar' ? (
        !loading && <CalendarView payments={payments} />
      ) : (
      <>
      {!loading && payments.length === 0 && (
        <p className={styles.muted}>No recurring payments yet. Add one above.</p>
      )}

      <div className={styles.grid}>
        {payments.map(p => {
          const status = p.current_status
          const isAutopay = status === 'autopay'
          const handled = status !== 'unpaid'
          const cardClass = isAutopay ? styles.cardAuto : handled ? styles.cardPaid : styles.cardUnpaid
          const due = dueDate(p.next_due_date)
          return (
            <div key={p.id} className={`${styles.card} ${cardClass}`}>
              <div className={styles.cardBody}>
                <div className={styles.cardTop}>
                  <span className={styles.dateChip} aria-hidden="true">
                    <span className={styles.dateChipMonth}>{due.month}</span>
                    <span className={styles.dateChipDay}>{due.day}</span>
                    <span className={styles.dateChipWeekday}>{due.weekday}</span>
                  </span>
                  <div className={styles.cardHeadings}>
                    <Link to={`/payments/${p.id}`} className={styles.paymentName}>{p.name}</Link>
                    <p className={styles.category}>{p.category} · {p.frequency}</p>
                  </div>
                  <span className={isAutopay ? styles.badgeAuto : handled ? styles.badgePaid : styles.badgeUnpaid}>
                    {isAutopay ? 'Auto' : handled ? 'Paid' : 'Unpaid'}
                  </span>
                </div>
                <p className={styles.amount}>
                  {p.amount_type === 'none' ? 'Scheduled' : formatCents(p.amount_cents)}
                  {p.amount_type === 'statement' && (
                    <span className={styles.amountTag}>statement balance</span>
                  )}
                </p>
                <p className={styles.due}>Next due {parseDateOnly(p.next_due_date).toLocaleDateString()}</p>
              </div>
              <div className={styles.cardFooter}>
                <div className={styles.actions}>
                  {handled ? (
                    <button
                      className={styles.toggleBtn}
                      onClick={() => markUnpaid(p.id, p.current_period_key)}
                    >
                      Mark Unpaid
                    </button>
                  ) : (
                    <>
                      <button
                        className={styles.toggleBtn}
                        onClick={() => markPaid(p.id, p.current_period_key)}
                      >
                        Mark Paid
                      </button>
                      <button
                        className={styles.autopayBtn}
                        onClick={() => markAutopay(p.id, p.current_period_key)}
                      >
                        Autopay
                      </button>
                    </>
                  )}
                </div>
                <button
                  className={styles.deleteBtn}
                  onClick={() => confirm(`Delete "${p.name}"?`) && deletePayment(p.id)}
                >
                  Delete
                </button>
              </div>
            </div>
          )
        })}
      </div>
      </>
      )}
    </div>
  )
}
