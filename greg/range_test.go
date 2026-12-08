package greg_test

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/hebcal/hebcal-go/greg"
)

// The ends of the supported range, and the Gregorian changeover, must
// round-trip exactly.
func TestRoundTripExtremes(t *testing.T) {
	for _, tc := range []struct {
		year  int
		month time.Month
		day   int
		rd    greg.RD
	}{
		{greg.MinYear, time.January, 1, -1373707}, // first day ToRD accepts
		{-3761, time.October, 7, -1373427},        // 1 Tishrei of Hebrew year 1
		{-1, time.December, 31, -2},               // last day BCE
		{1, time.January, 1, -1},                  // Julian 1/1/1 CE
		{1, time.January, 3, 1},                   // R.D. 1 (Gregorian 1/1/1)
		{1752, time.September, 2, 639796},         // last Julian day
		{1752, time.September, 14, 639797},        // first Gregorian day
		{9999, time.December, 31, 3652059},
		{greg.MaxYear, time.January, 1, 10594224},
		{29007, time.December, 31, 10594588}, // last day ToRD accepts
	} {
		rd, err := greg.ToRD(tc.year, tc.month, tc.day)
		if err != nil || rd != tc.rd {
			t.Errorf("ToRD(%d, %v, %d) = %d, %v; want %d", tc.year, tc.month, tc.day, rd, err, tc.rd)
		}
		y, m, d := greg.FromRD(tc.rd)
		if y != tc.year || m != tc.month || d != tc.day {
			t.Errorf("FromRD(%d) = %d-%v-%d, want %d-%v-%d", tc.rd, y, m, d, tc.year, tc.month, tc.day)
		}
	}
}

func TestProlepticRoundTripExtremes(t *testing.T) {
	for _, tc := range []struct {
		year  int
		month time.Month
		day   int
		rd    greg.RD
	}{
		{greg.MinYear, time.January, 1, -1374042},
		{1, time.January, 1, 1},
		{1752, time.September, 13, 639796},
		{1752, time.September, 14, 639797},
		{9999, time.December, 31, 3652059},
		{29007, time.December, 31, 10594588},
	} {
		rd, err := greg.ProlepticToRD(tc.year, tc.month, tc.day)
		if err != nil || rd != tc.rd {
			t.Errorf("ProlepticToRD(%d, %v, %d) = %d, %v; want %d", tc.year, tc.month, tc.day, rd, err, tc.rd)
		}
		y, m, d := greg.ProlepticFromRD(tc.rd)
		if y != tc.year || m != tc.month || d != tc.day {
			t.Errorf("ProlepticFromRD(%d) = %d-%v-%d, want %d-%v-%d", tc.rd, y, m, d, tc.year, tc.month, tc.day)
		}
	}
}

func TestToRDOutOfRange(t *testing.T) {
	for _, tc := range []struct {
		year  int
		month time.Month
		day   int
		want  error
	}{
		{greg.MaxYear + 1, time.January, 1, greg.ErrOutOfRange},
		{greg.MinYear - 1, time.December, 31, greg.ErrOutOfRange},
		{math.MaxInt32, time.January, 1, greg.ErrOutOfRange},
		{math.MinInt32, time.January, 1, greg.ErrOutOfRange},
		{2000, time.January, math.MaxInt32 + 1, greg.ErrInvalidDate},
		{2000, time.Month(math.MaxInt32 + 1), 1, greg.ErrInvalidDate},
		{9999, time.December, math.MaxInt32, greg.ErrInvalidDate},
		{0, time.January, 1, greg.ErrInvalidDate},
		{1752, time.September, 3, greg.ErrInvalidDate},
		{1752, time.September, 13, greg.ErrInvalidDate},
	} {
		rd, err := greg.ToRD(tc.year, tc.month, tc.day)
		if !errors.Is(err, tc.want) {
			t.Errorf("ToRD(%d, %d, %d) = %d, %v; want %v", tc.year, tc.month, tc.day, rd, err, tc.want)
		}
	}
	for _, year := range []int{greg.MaxYear + 1, greg.MinYear - 1} {
		if _, err := greg.ProlepticToRD(year, time.January, 1); !errors.Is(err, greg.ErrOutOfRange) {
			t.Errorf("ProlepticToRD(%d, January, 1): err = %v, want ErrOutOfRange", year, err)
		}
	}
	if _, err := greg.ProlepticToRD(9999, time.December, math.MaxInt32); !errors.Is(err, greg.ErrInvalidDate) {
		t.Errorf("ProlepticToRD with a huge day: err = %v, want ErrInvalidDate", err)
	}
	// proleptic year 0 is 1 BCE, and valid
	if _, err := greg.ProlepticToRD(0, time.January, 1); err != nil {
		t.Errorf("ProlepticToRD(0, January, 1): %v", err)
	}
}

// A month outside 1-12 or a day outside its month is an error, not a date
// that rolls over into the next month or year.
func TestToRDInvalidMonthDay(t *testing.T) {
	for _, tc := range []struct {
		year      int
		month     time.Month
		day       int
		julian    bool // valid for ToRD
		proleptic bool // valid for ProlepticToRD
	}{
		{2026, time.December, 31, true, true},
		{2026, time.December, 32, false, false},
		{2026, time.December, 40, false, false},
		{2026, time.April, 31, false, false},
		{2026, time.March, 0, false, false},
		{2026, time.March, -1, false, false},
		{2026, 0, 1, false, false},
		{2026, 13, 1, false, false},
		{2027, 15, 1, false, false},
		{2026, time.February, 29, false, false},
		{2028, time.February, 29, true, true},
		{2028, time.February, 30, false, false},
		{2000, time.February, 29, true, true},
		{1900, time.February, 29, false, false},
		// a Julian leap year, not a Gregorian one
		{1700, time.February, 29, true, false},
		{1752, time.August, 40, false, false},
		// 5 BCE: proleptic year -4 is a leap year; historical year -4 is not
		{-4, time.February, 29, false, true},
		{-5, time.February, 29, true, false},
	} {
		_, err := greg.ToRD(tc.year, tc.month, tc.day)
		if tc.julian && err != nil {
			t.Errorf("ToRD(%d, %d, %d): %v", tc.year, tc.month, tc.day, err)
		} else if !tc.julian && !errors.Is(err, greg.ErrInvalidDate) {
			t.Errorf("ToRD(%d, %d, %d): err = %v, want ErrInvalidDate", tc.year, tc.month, tc.day, err)
		}
		_, err = greg.ProlepticToRD(tc.year, tc.month, tc.day)
		if tc.proleptic && err != nil {
			t.Errorf("ProlepticToRD(%d, %d, %d): %v", tc.year, tc.month, tc.day, err)
		} else if !tc.proleptic && !errors.Is(err, greg.ErrInvalidDate) {
			t.Errorf("ProlepticToRD(%d, %d, %d): err = %v, want ErrInvalidDate", tc.year, tc.month, tc.day, err)
		}
	}
}

func TestMustToRDPanics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("MustToRD(29008, January, 1) did not panic")
		}
	}()
	greg.MustToRD(greg.MaxYear+1, time.January, 1)
}

// FromRD and ProlepticFromRD are total: every RD, even far outside the
// range ToRD accepts, gives a valid date, and the next RD the next date.
func TestFromRDTotal(t *testing.T) {
	for _, rd := range []greg.RD{math.MinInt32, math.MinInt32 + 1, -1373708, 10594589, math.MaxInt32 - 1, math.MaxInt32} {
		y, m, d := greg.FromRD(rd)
		if m < time.January || m > time.December || d < 1 || d > 31 || y == 0 {
			t.Errorf("FromRD(%d) = %d-%v-%d", rd, y, m, d)
		}
		y, m, d = greg.ProlepticFromRD(rd)
		if m < time.January || m > time.December || d < 1 || d > 31 {
			t.Errorf("ProlepticFromRD(%d) = %d-%v-%d", rd, y, m, d)
		}
	}
	y, m, d := greg.FromRD(math.MaxInt32)
	if y != 5879611 || m != time.July || d != 11 {
		t.Errorf("FromRD(MaxInt32) = %d-%v-%d, want 5879611-July-11", y, m, d)
	}
}

func TestRDWeekday(t *testing.T) {
	for _, tc := range []struct {
		rd   greg.RD
		want time.Weekday
	}{
		{1, time.Monday},
		{0, time.Sunday},
		{-1, time.Saturday},
		{-7, time.Sunday},
		{-1373427, time.Monday}, // 1 Tishrei of Hebrew year 1 (Molad BaHaRaD, Monday)
		{738946, time.Friday},   // 3/1/2024
	} {
		if got := tc.rd.Weekday(); got != tc.want {
			t.Errorf("RD(%d).Weekday() = %v, want %v", tc.rd, got, tc.want)
		}
	}
}

func TestRDOnOrBefore(t *testing.T) {
	for rd := greg.RD(-20); rd <= 20; rd++ {
		for dow := time.Sunday; dow <= time.Saturday; dow++ {
			got := rd.OnOrBefore(dow)
			if got > rd || rd-got > 6 || got.Weekday() != dow {
				t.Fatalf("RD(%d).OnOrBefore(%v) = %d", rd, dow, got)
			}
		}
	}
}
