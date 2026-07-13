import { useEffect, useState, useCallback } from 'react'
import { useNavigate, useParams, Link } from 'react-router-dom'
import { paymentsApi, type PaymentInput } from '@/api/payments'
import { usePaymentHistory } from '@/hooks/usePaymentHistory'
import PaymentForm from '@/components/payments/PaymentForm'
import type { Payment } from '@/types/payment'
import { formatCents } from '@/lib/money'
import { parseDateOnly } from '@/lib/frequency'
import styles from './PaymentDetailPage.module.css'

export default function PaymentDetailPage() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const [payment, setPayment] = useState<Payment | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  const { logs, loading: logsLoading, reload: reloadLogs } = usePaymentHistory(id ?? '')

  const load = useCallback(async () => {
    if (!id) return
    setLoading(true)
    setError(null)
    try {
      setPayment(await paymentsApi.get(id))
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Unknown error')
    } finally {
      setLoading(false)
    }
  }, [id])

  useEffect(() => { load() }, [load])

  if (!id) return null

  const handleUpdate = async (input: PaymentInput) => {
    await paymentsApi.update(id, input)
    await load()
  }

  const handleDelete = async () => {
    if (!payment || !confirm(`Delete "${payment.name}"?`)) return
    await paymentsApi.delete(id)
    navigate('/')
  }

  const setStatus = async (periodKey: string, status: 'paid' | 'autopay' | 'unpaid') => {
    if (status === 'paid') await paymentsApi.markPaid(id, periodKey)
    else if (status === 'autopay') await paymentsApi.markAutopay(id, periodKey)
    else await paymentsApi.markUnpaid(id, periodKey)
    await reloadLogs()
  }

  return (
    <div>
      <Link to="/" className={styles.back}>&larr; Back to payments</Link>

      {error && <p className={styles.error}>{error}</p>}
      {loading && <p className={styles.muted}>Loading…</p>}

      {payment && (
        <>
          <div className={styles.header}>
            <h1 className={styles.title}>{payment.name}</h1>
            <button className={styles.deleteBtn} onClick={handleDelete}>Delete</button>
          </div>

          <PaymentForm initial={payment} submitLabel="Save Changes" onSubmit={handleUpdate} />

          <h2 className={styles.subtitle}>History</h2>
          {logsLoading && <p className={styles.muted}>Loading history…</p>}
          {!logsLoading && logs.length === 0 && <p className={styles.muted}>No history yet.</p>}

          {logs.length > 0 && (
            <table className={styles.table}>
              <thead>
                <tr>
                  <th>Period</th>
                  <th>Due Date</th>
                  <th>Status</th>
                  <th>Amount Paid</th>
                  <th></th>
                </tr>
              </thead>
              <tbody>
                {logs.map(log => {
                  const isAutopay = log.status === 'autopay'
                  const handled = log.status !== 'unpaid'
                  return (
                    <tr key={log.period_key}>
                      <td>{log.period_key}</td>
                      <td>{parseDateOnly(log.due_date).toLocaleDateString()}</td>
                      <td>
                        <span className={isAutopay ? styles.badgeAuto : handled ? styles.badgePaid : styles.badgeUnpaid}>
                          {isAutopay ? 'Auto' : handled ? 'Paid' : 'Unpaid'}
                        </span>
                      </td>
                      <td>{log.amount_paid_cents != null ? formatCents(log.amount_paid_cents) : '—'}</td>
                      <td>
                        <div className={styles.actions}>
                          {handled ? (
                            <button className={styles.toggleBtn} onClick={() => setStatus(log.period_key, 'unpaid')}>
                              Mark Unpaid
                            </button>
                          ) : (
                            <>
                              <button className={styles.toggleBtn} onClick={() => setStatus(log.period_key, 'paid')}>
                                Mark Paid
                              </button>
                              <button className={styles.autopayBtn} onClick={() => setStatus(log.period_key, 'autopay')}>
                                Autopay
                              </button>
                            </>
                          )}
                        </div>
                      </td>
                    </tr>
                  )
                })}
              </tbody>
            </table>
          )}
        </>
      )}
    </div>
  )
}
