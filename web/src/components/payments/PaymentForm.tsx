import { useState } from 'react'
import type { PaymentInput } from '@/api/payments'
import { FREQUENCIES, CATEGORY_SUGGESTIONS, type Frequency, type Payment } from '@/types/payment'
import { dollarsToCents } from '@/lib/money'
import DatePicker from '@/components/ui/DatePicker'
import styles from './PaymentForm.module.css'

interface Props {
  initial?: Payment
  submitLabel: string
  onSubmit: (input: PaymentInput) => Promise<void>
}

export default function PaymentForm({ initial, submitLabel, onSubmit }: Props) {
  const [name, setName] = useState(initial?.name ?? '')
  const [amount, setAmount] = useState(initial ? (initial.amount_cents / 100).toString() : '')
  const [category, setCategory] = useState(initial?.category ?? '')
  const [frequency, setFrequency] = useState<Frequency>(initial?.frequency ?? 'monthly')
  const [anchorDate, setAnchorDate] = useState(initial?.anchor_date?.slice(0, 10) ?? '')
  const [notes, setNotes] = useState(initial?.notes ?? '')
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const valid = name.trim() && category.trim() && anchorDate && dollarsToCents(amount) > 0

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!valid) return
    setSubmitting(true)
    setError(null)
    try {
      await onSubmit({
        name: name.trim(),
        amount_cents: dollarsToCents(amount),
        category: category.trim(),
        frequency,
        anchor_date: anchorDate,
        notes: notes.trim(),
        active: initial?.active ?? true,
      })
      if (!initial) {
        setName('')
        setAmount('')
        setCategory('')
        setNotes('')
        setAnchorDate('')
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Unknown error')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <form className={styles.form} onSubmit={handleSubmit}>
      {error && <p className={styles.error}>{error}</p>}
      <div className={styles.row}>
        <input
          className={styles.input}
          type="text"
          placeholder="Name (e.g. Chase Credit Card)"
          value={name}
          onChange={e => setName(e.target.value)}
        />
        <input
          className={styles.input}
          type="number"
          step="0.01"
          min="0"
          placeholder="Amount"
          value={amount}
          onChange={e => setAmount(e.target.value)}
        />
      </div>
      <div className={styles.row}>
        <input
          className={styles.input}
          type="text"
          list="category-suggestions"
          placeholder="Category"
          value={category}
          onChange={e => setCategory(e.target.value)}
        />
        <datalist id="category-suggestions">
          {CATEGORY_SUGGESTIONS.map(c => <option key={c} value={c} />)}
        </datalist>
        <select
          className={styles.input}
          value={frequency}
          onChange={e => setFrequency(e.target.value as Frequency)}
        >
          {FREQUENCIES.map(f => (
            <option key={f.value} value={f.value}>{f.label}</option>
          ))}
        </select>
        <DatePicker
          value={anchorDate}
          onChange={setAnchorDate}
          placeholder="Anchor date"
        />
      </div>
      <input
        className={styles.input}
        type="text"
        placeholder="Notes (optional)"
        value={notes}
        onChange={e => setNotes(e.target.value)}
      />
      <button className={styles.btn} type="submit" disabled={submitting || !valid}>
        {submitting ? 'Saving…' : submitLabel}
      </button>
    </form>
  )
}
