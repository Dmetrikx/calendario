import { useState } from 'react'
import type { PaymentInput } from '@/api/payments'
import {
  FREQUENCIES,
  AMOUNT_TYPES,
  CATEGORY_SUGGESTIONS,
  type Frequency,
  type AmountType,
  type Payment,
} from '@/types/payment'
import { dollarsToCents } from '@/lib/money'
import DatePicker from '@/components/ui/DatePicker'
import styles from './PaymentForm.module.css'

interface Props {
  initial?: Payment
  submitLabel: string
  onSubmit: (input: PaymentInput) => Promise<void>
}

const AMOUNT_LABELS: Record<AmountType, string> = {
  recurring: 'Amount',
  statement: 'Last statement balance',
  none: '',
}

export default function PaymentForm({ initial, submitLabel, onSubmit }: Props) {
  const [name, setName] = useState(initial?.name ?? '')
  const [amount, setAmount] = useState(initial ? (initial.amount_cents / 100).toString() : '')
  const [amountType, setAmountType] = useState<AmountType>(initial?.amount_type ?? 'recurring')
  const [category, setCategory] = useState(initial?.category ?? '')
  const [frequency, setFrequency] = useState<Frequency>(initial?.frequency ?? 'monthly')
  const [anchorDate, setAnchorDate] = useState(initial?.anchor_date?.slice(0, 10) ?? '')
  const [notes, setNotes] = useState(initial?.notes ?? '')
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const amountCents = dollarsToCents(amount)
  // Recurring needs a positive amount; a statement balance may be zero (not
  // yet known); a scheduled-only payment needs no amount at all.
  const amountValid =
    amountType === 'recurring' ? amountCents > 0 : amountType === 'statement' ? amountCents >= 0 : true
  const valid = Boolean(name.trim() && category.trim() && anchorDate && amountValid)

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!valid) return
    setSubmitting(true)
    setError(null)
    try {
      await onSubmit({
        name: name.trim(),
        amount_cents: amountType === 'none' ? 0 : amountCents,
        amount_type: amountType,
        category: category.trim(),
        frequency,
        anchor_date: anchorDate,
        notes: notes.trim(),
        active: initial?.active ?? true,
      })
      if (!initial) {
        setName('')
        setAmount('')
        setAmountType('recurring')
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
        <select
          className={styles.input}
          value={amountType}
          onChange={e => setAmountType(e.target.value as AmountType)}
          aria-label="Amount type"
        >
          {AMOUNT_TYPES.map(t => (
            <option key={t.value} value={t.value}>{t.label}</option>
          ))}
        </select>
      </div>
      {amountType !== 'none' ? (
        <div className={styles.row}>
          <input
            className={styles.input}
            type="number"
            step="0.01"
            min="0"
            placeholder={AMOUNT_LABELS[amountType]}
            value={amount}
            onChange={e => setAmount(e.target.value)}
          />
        </div>
      ) : (
        <p className={styles.hint}>{AMOUNT_TYPES.find(t => t.value === 'none')?.hint}</p>
      )}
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
