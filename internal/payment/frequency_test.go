package payment

import (
	"testing"
	"time"
)

func d(s string) time.Time {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestNextOccurrence_MonthlyClampsAtMonthEnd(t *testing.T) {
	anchor := d("2026-01-31")
	// Feb has 28 days in 2026 (not a leap year) -> clamped to Feb 28.
	got := NextOccurrence(anchor, FrequencyMonthly, anchor)
	want := d("2026-02-28")
	if !got.Equal(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestNextOccurrence_MonthlyDoesNotRatchetDownPermanently(t *testing.T) {
	anchor := d("2026-01-31")
	// Jan 31 -> Feb 28 (clamped) -> Mar 31 (back to anchor day, not Mar 28).
	feb := NextOccurrence(anchor, FrequencyMonthly, anchor)
	mar := NextOccurrence(anchor, FrequencyMonthly, feb)
	want := d("2026-03-31")
	if !mar.Equal(want) {
		t.Fatalf("got %v, want %v", mar, want)
	}
}

func TestCurrentOccurrence_AnnualLeapYearClamp(t *testing.T) {
	anchor := d("2024-02-29") // 2024 is a leap year
	// 2025 is not a leap year -> clamped to Feb 28.
	got := CurrentOccurrence(anchor, FrequencyAnnual, d("2025-06-01"))
	want := d("2025-02-28")
	if !got.Equal(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestCurrentOccurrence_FutureAnchorReturnsAnchor(t *testing.T) {
	anchor := d("2030-01-01")
	got := CurrentOccurrence(anchor, FrequencyMonthly, d("2026-01-01"))
	if !got.Equal(anchor) {
		t.Fatalf("got %v, want anchor %v", got, anchor)
	}
}

func TestOccurrences_WeeklyAcrossYearBoundary(t *testing.T) {
	anchor := d("2025-12-15")
	got := Occurrences(anchor, FrequencyWeekly, d("2025-12-01"), d("2026-01-15"))
	want := []time.Time{
		d("2025-12-15"), d("2025-12-22"), d("2025-12-29"),
		d("2026-01-05"), d("2026-01-12"),
	}
	if len(got) != len(want) {
		t.Fatalf("got %d occurrences, want %d: %v", len(got), len(want), got)
	}
	for i := range want {
		if !got[i].Equal(want[i]) {
			t.Errorf("occurrence[%d] = %v, want %v", i, got[i], want[i])
		}
	}
}

func TestOccurrences_BiweeklyAcrossYearBoundary(t *testing.T) {
	anchor := d("2025-12-18")
	got := Occurrences(anchor, FrequencyBiweekly, d("2025-12-01"), d("2026-01-20"))
	want := []time.Time{d("2025-12-18"), d("2026-01-01"), d("2026-01-15")}
	if len(got) != len(want) {
		t.Fatalf("got %d occurrences, want %d: %v", len(got), len(want), got)
	}
	for i := range want {
		if !got[i].Equal(want[i]) {
			t.Errorf("occurrence[%d] = %v, want %v", i, got[i], want[i])
		}
	}
}

func TestPeriodKey(t *testing.T) {
	cases := []struct {
		freq Frequency
		date time.Time
		want string
	}{
		{FrequencyMonthly, d("2026-07-15"), "2026-07"},
		{FrequencyQuarterly, d("2026-08-01"), "2026-Q3"},
		{FrequencyQuarterly, d("2026-01-01"), "2026-Q1"},
		{FrequencyQuarterly, d("2026-12-31"), "2026-Q4"},
		{FrequencyAnnual, d("2026-03-01"), "2026"},
		{FrequencyWeekly, d("2026-06-29"), "2026-06-29"},
		{FrequencyBiweekly, d("2026-06-29"), "2026-06-29"},
	}
	for _, c := range cases {
		got := PeriodKey(c.freq, c.date)
		if got != c.want {
			t.Errorf("PeriodKey(%s, %v) = %q, want %q", c.freq, c.date, got, c.want)
		}
	}
}

func TestLastOccurrences_ReturnsMostRecentNOldestFirst(t *testing.T) {
	anchor := d("2025-01-15")
	got := LastOccurrences(anchor, FrequencyMonthly, d("2026-04-20"), 3)
	want := []time.Time{d("2026-02-15"), d("2026-03-15"), d("2026-04-15")}
	if len(got) != len(want) {
		t.Fatalf("got %d occurrences, want %d: %v", len(got), len(want), got)
	}
	for i := range want {
		if !got[i].Equal(want[i]) {
			t.Errorf("occurrence[%d] = %v, want %v", i, got[i], want[i])
		}
	}
}

func TestLastOccurrences_StopsAtAnchorWhenFewerThanN(t *testing.T) {
	anchor := d("2026-01-15")
	got := LastOccurrences(anchor, FrequencyMonthly, d("2026-03-20"), 10)
	want := []time.Time{d("2026-01-15"), d("2026-02-15"), d("2026-03-15")}
	if len(got) != len(want) {
		t.Fatalf("got %d occurrences, want %d: %v", len(got), len(want), got)
	}
	for i := range want {
		if !got[i].Equal(want[i]) {
			t.Errorf("occurrence[%d] = %v, want %v", i, got[i], want[i])
		}
	}
}

func TestLastOccurrences_FutureAnchorReturnsNil(t *testing.T) {
	anchor := d("2030-01-01")
	got := LastOccurrences(anchor, FrequencyMonthly, d("2026-01-01"), 5)
	if got != nil {
		t.Fatalf("got %v, want nil", got)
	}
}
