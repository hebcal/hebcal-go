package hebcal

import (
	"testing"
	"time"

	"github.com/hebcal/hebcal-go/greg"
)

// TestGregorianMonthRange pins the first and last day of a calendar limited
// to one Gregorian month, on both the historical calendar and, with NoJulian,
// the proleptic one.
func TestGregorianMonthRange(t *testing.T) {
	cases := []struct {
		name     string
		year     int
		month    time.Month
		noJulian bool
		lastDay  int
		days     int
	}{
		// 1700 is a leap year only on the Julian calendar
		{"Julian Feb 1700", 1700, time.February, false, 29, 29},
		{"proleptic Feb 1700", 1700, time.February, true, 28, 28},
		{"proleptic Feb 1600", 1600, time.February, true, 29, 29},
		{"proleptic Feb 1900", 1900, time.February, true, 28, 28},
		// 5 BCE is -5 with no year 0, and -4 with one
		{"Julian Feb 5 BCE", -5, time.February, false, 29, 29},
		{"proleptic Feb 5 BCE", -4, time.February, true, 29, 29},
		{"proleptic Feb 6 BCE", -5, time.February, true, 28, 28},
		// the days from 3 to 13 September 1752 never occurred
		{"Sep 1752", 1752, time.September, false, 30, 19},
		{"proleptic Sep 1752", 1752, time.September, true, 30, 30},
		{"Dec 1 BCE", -1, time.December, false, 31, 31},
		{"Dec 2026", 2026, time.December, false, 31, 31},
		{"Dec of the last year", greg.MaxYear, time.December, false, 31, 31},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			start, end, err := getStartAndEnd(&Options{Year: c.year, Month: c.month, NoJulian: c.noJulian})
			if err != nil {
				t.Fatal(err)
			}
			fromRD := greg.FromRD
			if c.noJulian {
				fromRD = greg.ProlepticFromRD
			}
			if y, m, d := fromRD(start); y != c.year || m != c.month || d != 1 {
				t.Errorf("starts %d-%d-%d, want day 1 of %d-%d", y, m, d, c.year, c.month)
			}
			if y, m, d := fromRD(end); y != c.year || m != c.month || d != c.lastDay {
				t.Errorf("ends %d-%d-%d, want %d-%d-%d", y, m, d, c.year, c.month, c.lastDay)
			}
			if got := int(end-start) + 1; got != c.days {
				t.Errorf("%d days, want %d", got, c.days)
			}
		})
	}
}
