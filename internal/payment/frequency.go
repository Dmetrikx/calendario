package payment

import (
	"strconv"
	"time"
)

func normalize(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

func daysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

// addMonthsClamped adds months to t's year/month, keeping the day fixed at
// anchorDay unless the target month is shorter, in which case it clamps to
// the target month's last day. anchorDay must always be the *original*
// anchor's day-of-month — reusing a previously clamped day would ratchet
// the due date down permanently (e.g. Jan 31 -> Feb 28 -> Mar 28 instead of
// Mar 31).
func addMonthsClamped(t time.Time, months, anchorDay int) time.Time {
	firstOfMonth := time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, time.UTC)
	target := firstOfMonth.AddDate(0, months, 0)
	day := anchorDay
	if maxDay := daysInMonth(target.Year(), target.Month()); day > maxDay {
		day = maxDay
	}
	return time.Date(target.Year(), target.Month(), day, 0, 0, 0, 0, time.UTC)
}

func stepForward(t time.Time, freq Frequency, anchorDay int) time.Time {
	switch freq {
	case FrequencyWeekly:
		return t.AddDate(0, 0, 7)
	case FrequencyBiweekly:
		return t.AddDate(0, 0, 14)
	case FrequencyMonthly:
		return addMonthsClamped(t, 1, anchorDay)
	case FrequencyQuarterly:
		return addMonthsClamped(t, 3, anchorDay)
	case FrequencyAnnual:
		return addMonthsClamped(t, 12, anchorDay)
	}
	return t
}

func stepBackward(t time.Time, freq Frequency, anchorDay int) time.Time {
	switch freq {
	case FrequencyWeekly:
		return t.AddDate(0, 0, -7)
	case FrequencyBiweekly:
		return t.AddDate(0, 0, -14)
	case FrequencyMonthly:
		return addMonthsClamped(t, -1, anchorDay)
	case FrequencyQuarterly:
		return addMonthsClamped(t, -3, anchorDay)
	case FrequencyAnnual:
		return addMonthsClamped(t, -12, anchorDay)
	}
	return t
}

// CurrentOccurrence returns the most recent occurrence on or before asOf. If
// the anchor itself is after asOf (the payment hasn't started yet), it
// returns the anchor.
func CurrentOccurrence(anchor time.Time, freq Frequency, asOf time.Time) time.Time {
	anchor = normalize(anchor)
	asOf = normalize(asOf)
	if anchor.After(asOf) {
		return anchor
	}
	anchorDay := anchor.Day()
	occ := anchor
	for {
		next := stepForward(occ, freq, anchorDay)
		if next.After(asOf) {
			return occ
		}
		occ = next
	}
}

// NextOccurrence returns the earliest occurrence strictly after asOf.
func NextOccurrence(anchor time.Time, freq Frequency, asOf time.Time) time.Time {
	anchor = normalize(anchor)
	asOf = normalize(asOf)
	anchorDay := anchor.Day()
	occ := anchor
	for !occ.After(asOf) {
		occ = stepForward(occ, freq, anchorDay)
	}
	return occ
}

// PeriodKey formats a due date into the canonical period identifier for the
// given frequency: "2026-07" monthly, "2026-Q3" quarterly, "2026" annual,
// "2026-06-29" (ISO date) weekly/biweekly.
func PeriodKey(freq Frequency, dueDate time.Time) string {
	dueDate = normalize(dueDate)
	switch freq {
	case FrequencyMonthly:
		return dueDate.Format("2006-01")
	case FrequencyQuarterly:
		q := (int(dueDate.Month())-1)/3 + 1
		return dueDate.Format("2006") + "-Q" + strconv.Itoa(q)
	case FrequencyAnnual:
		return dueDate.Format("2006")
	default: // weekly, biweekly
		return dueDate.Format("2006-01-02")
	}
}

// Occurrences returns every occurrence in [from, to] inclusive.
func Occurrences(anchor time.Time, freq Frequency, from, to time.Time) []time.Time {
	anchor = normalize(anchor)
	from = normalize(from)
	to = normalize(to)
	anchorDay := anchor.Day()

	occ := anchor
	for occ.Before(from) {
		occ = stepForward(occ, freq, anchorDay)
	}

	var out []time.Time
	for !occ.After(to) {
		out = append(out, occ)
		occ = stepForward(occ, freq, anchorDay)
	}
	return out
}

// LastOccurrences returns up to n most recent occurrences on or before asOf,
// oldest first. Returns nil if the anchor is still in the future.
func LastOccurrences(anchor time.Time, freq Frequency, asOf time.Time, n int) []time.Time {
	if n <= 0 {
		return nil
	}
	anchor = normalize(anchor)
	asOf = normalize(asOf)
	current := CurrentOccurrence(anchor, freq, asOf)
	if current.After(asOf) {
		return nil
	}
	anchorDay := anchor.Day()
	out := make([]time.Time, 0, n)
	occ := current
	for i := 0; i < n; i++ {
		out = append(out, occ)
		if !occ.After(anchor) {
			break
		}
		occ = stepBackward(occ, freq, anchorDay)
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}
