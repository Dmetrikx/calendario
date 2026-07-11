import { useEffect, useRef, useState } from 'react'
import styles from './DatePicker.module.css'

interface Props {
  value: string // 'YYYY-MM-DD' or ''
  onChange: (value: string) => void
  placeholder?: string
}

const WEEKDAYS = ['Su', 'Mo', 'Tu', 'We', 'Th', 'Fr', 'Sa']
const MONTHS = [
  'January', 'February', 'March', 'April', 'May', 'June',
  'July', 'August', 'September', 'October', 'November', 'December',
]

// Parse/format 'YYYY-MM-DD' in local time (avoid UTC shift from new Date(string)).
function parseISO(value: string): Date | null {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(value)
  if (!m) return null
  return new Date(Number(m[1]), Number(m[2]) - 1, Number(m[3]))
}

function toISO(d: Date): string {
  const y = d.getFullYear()
  const mo = String(d.getMonth() + 1).padStart(2, '0')
  const da = String(d.getDate()).padStart(2, '0')
  return `${y}-${mo}-${da}`
}

function sameDay(a: Date, b: Date): boolean {
  return a.getFullYear() === b.getFullYear() && a.getMonth() === b.getMonth() && a.getDate() === b.getDate()
}

export default function DatePicker({ value, onChange, placeholder = 'Pick a date' }: Props) {
  const selected = parseISO(value)
  const [open, setOpen] = useState(false)
  const [view, setView] = useState(() => selected ?? new Date())
  const rootRef = useRef<HTMLDivElement>(null)

  // Keep the visible month in sync when a value arrives/changes while closed.
  useEffect(() => {
    if (selected) setView(selected)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [value])

  useEffect(() => {
    if (!open) return
    const onDown = (e: MouseEvent) => {
      if (rootRef.current && !rootRef.current.contains(e.target as Node)) setOpen(false)
    }
    const onKey = (e: KeyboardEvent) => { if (e.key === 'Escape') setOpen(false) }
    document.addEventListener('mousedown', onDown)
    document.addEventListener('keydown', onKey)
    return () => {
      document.removeEventListener('mousedown', onDown)
      document.removeEventListener('keydown', onKey)
    }
  }, [open])

  const today = new Date()
  const year = view.getFullYear()
  const month = view.getMonth()
  const firstWeekday = new Date(year, month, 1).getDay()
  const daysInMonth = new Date(year, month + 1, 0).getDate()

  const cells: (Date | null)[] = []
  for (let i = 0; i < firstWeekday; i++) cells.push(null)
  for (let d = 1; d <= daysInMonth; d++) cells.push(new Date(year, month, d))

  const shiftMonth = (delta: number) => setView(new Date(year, month + delta, 1))

  const pick = (d: Date) => {
    onChange(toISO(d))
    setOpen(false)
  }

  const label = selected
    ? selected.toLocaleDateString('en-US', { year: 'numeric', month: 'short', day: 'numeric' })
    : ''

  return (
    <div className={styles.root} ref={rootRef}>
      <button
        type="button"
        className={`${styles.trigger} ${!label ? styles.placeholder : ''}`}
        onClick={() => setOpen(o => !o)}
        aria-haspopup="dialog"
        aria-expanded={open}
      >
        <span className={styles.calIcon} aria-hidden="true" />
        <span>{label || placeholder}</span>
      </button>

      {open && (
        <div className={styles.popup} role="dialog">
          <div className={styles.head}>
            <button type="button" className={styles.nav} onClick={() => shiftMonth(-1)} aria-label="Previous month">‹</button>
            <span className={styles.monthLabel}>{MONTHS[month]} {year}</span>
            <button type="button" className={styles.nav} onClick={() => shiftMonth(1)} aria-label="Next month">›</button>
          </div>

          <div className={styles.weekdays}>
            {WEEKDAYS.map(w => <span key={w} className={styles.weekday}>{w}</span>)}
          </div>

          <div className={styles.grid}>
            {cells.map((d, i) =>
              d === null ? (
                <span key={`e${i}`} className={styles.empty} />
              ) : (
                <button
                  key={toISO(d)}
                  type="button"
                  className={[
                    styles.day,
                    selected && sameDay(d, selected) ? styles.daySelected : '',
                    sameDay(d, today) ? styles.dayToday : '',
                  ].join(' ')}
                  onClick={() => pick(d)}
                >
                  {d.getDate()}
                </button>
              )
            )}
          </div>

          <div className={styles.foot}>
            <button type="button" className={styles.todayBtn} onClick={() => pick(today)}>Today</button>
            {value && (
              <button type="button" className={styles.clearBtn} onClick={() => { onChange(''); setOpen(false) }}>Clear</button>
            )}
          </div>
        </div>
      )}
    </div>
  )
}
