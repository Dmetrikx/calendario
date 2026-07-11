import { Link } from 'react-router-dom'
import { usePayments } from '@/hooks/usePayments'
import PaymentForm from '@/components/payments/PaymentForm'
import { formatCents } from '@/lib/money'
import styles from './PaymentsPage.module.css'

export default function PaymentsPage() {
  const { payments, loading, error, createPayment, deletePayment, markPaid, markUnpaid } = usePayments()

  const toggleStatus = (id: string, periodKey: string, isPaid: boolean) => {
    if (isPaid) {
      markUnpaid(id, periodKey)
    } else {
      markPaid(id, periodKey)
    }
  }

  return (
    <div>
      <div className={styles.header}>
        <h1 className={styles.title}>Payments</h1>
      </div>

      <PaymentForm submitLabel="Add Payment" onSubmit={createPayment} />

      {error && <p className={styles.error}>{error}</p>}
      {loading && <p className={styles.muted}>Loading…</p>}

      {!loading && payments.length === 0 && (
        <p className={styles.muted}>No recurring payments yet. Add one above.</p>
      )}

      <div className={styles.grid}>
        {payments.map(p => {
          const isPaid = p.current_status === 'paid'
          return (
            <div key={p.id} className={styles.card}>
              <div className={styles.cardBody}>
                <div className={styles.cardTop}>
                  <Link to={`/payments/${p.id}`} className={styles.paymentName}>{p.name}</Link>
                  <span className={isPaid ? styles.badgePaid : styles.badgeUnpaid}>
                    {isPaid ? 'Paid' : 'Unpaid'}
                  </span>
                </div>
                <p className={styles.category}>{p.category} · {p.frequency}</p>
                <p className={styles.amount}>{formatCents(p.amount_cents)}</p>
                <p className={styles.due}>Next due {new Date(p.next_due_date).toLocaleDateString()}</p>
              </div>
              <div className={styles.cardFooter}>
                <button
                  className={styles.toggleBtn}
                  onClick={() => toggleStatus(p.id, p.current_period_key, isPaid)}
                >
                  {isPaid ? 'Mark Unpaid' : 'Mark Paid'}
                </button>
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
    </div>
  )
}
