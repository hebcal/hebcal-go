package hdate_test

import (
	"encoding/json"
	"errors"
	"math"
	"testing"
	"time"
	"unsafe"

	"github.com/hebcal/hebcal-go/greg"
	"github.com/hebcal/hebcal-go/hdate"
)

func TestSizeofHDate(t *testing.T) {
	if got := unsafe.Sizeof(hdate.HDate{}); got != 8 {
		t.Errorf("unsafe.Sizeof(HDate{}) = %d, want 8", got)
	}
}

// Both directions must agree at the ends of the range and around the
// Gregorian changeover.
func TestRoundTripExtremes(t *testing.T) {
	for _, tc := range []struct {
		rd                 greg.RD
		hy                 int
		hm                 hdate.HMonth
		hd                 int
		gy                 int
		gm                 time.Month
		gd                 int
		prolepticGregorian bool
	}{
		{hdate.Epoch + 1, 1, hdate.Tishrei, 1, -3761, time.October, 7, false},
		{-1, 3761, hdate.Tevet, 16, 1, time.January, 1, false},            // Julian 1/1/1
		{1, 3761, hdate.Tevet, 18, 1, time.January, 1, true},              // proleptic 1/1/1
		{639796, 5513, hdate.Tishrei, 5, 1752, time.September, 2, false},  // last Julian day
		{639797, 5513, hdate.Tishrei, 6, 1752, time.September, 14, false}, // first Gregorian day
		{3652059, 13760, hdate.Cheshvan, 28, 9999, time.December, 31, false},
		{3652355, 13760, hdate.Elul, 29, 10000, time.October, 22, false},
		{3652356, 13761, hdate.Tishrei, 1, 10000, time.October, 23, false},
		{10594224, 32766, hdate.Elul, 23, 29007, time.January, 1, false},
		{10594231, 32767, hdate.Tishrei, 1, 29007, time.January, 8, false},
		{10594588, 32767, hdate.Elul, 4, 29007, time.December, 31, false},
		{10594613, 32767, hdate.Elul, 29, 29008, time.January, 25, false}, // last supported day
	} {
		hd, err := hdate.FromRD(tc.rd)
		if err != nil || hd.Year() != tc.hy || hd.Month() != tc.hm || hd.Day() != tc.hd {
			t.Errorf("FromRD(%d) = %v, %v; want %d %v %d", tc.rd, hd, err, tc.hy, tc.hm, tc.hd)
			continue
		}
		if rd, err := hdate.ToRD(tc.hy, tc.hm, tc.hd); err != nil || rd != tc.rd {
			t.Errorf("ToRD(%d, %v, %d) = %d, %v; want %d", tc.hy, tc.hm, tc.hd, rd, err, tc.rd)
		}
		if nd, err := hdate.New(tc.hy, tc.hm, tc.hd); err != nil || nd != hd {
			t.Errorf("New(%d, %v, %d) = %+v, %v; want %+v", tc.hy, tc.hm, tc.hd, nd, err, hd)
		}
		var gy, gd int
		var gm time.Month
		if tc.prolepticGregorian {
			gy, gm, gd = hd.ProlepticGreg()
		} else {
			gy, gm, gd = hd.Greg()
		}
		if gy != tc.gy || gm != tc.gm || gd != tc.gd {
			t.Errorf("%v Greg() = %d-%v-%d, want %d-%v-%d", hd, gy, gm, gd, tc.gy, tc.gm, tc.gd)
		}
		if tc.gy > greg.MaxYear {
			continue // a valid HDate, but past the years greg.ToRD accepts
		}
		var back hdate.HDate
		if tc.prolepticGregorian {
			back, err = hdate.FromProlepticGregorian(tc.gy, tc.gm, tc.gd)
		} else {
			back, err = hdate.FromGregorian(tc.gy, tc.gm, tc.gd)
		}
		if err != nil || back != hd {
			t.Errorf("from Gregorian %d-%v-%d = %v, %v; want %v", tc.gy, tc.gm, tc.gd, back, err, hd)
		}
	}
}

func TestOutOfRange(t *testing.T) {
	for _, year := range []int{0, -1, hdate.MaxYear + 1, math.MaxInt16 + 1, math.MaxInt32, math.MinInt32} {
		if _, err := hdate.New(year, hdate.Tishrei, 1); !errors.Is(err, hdate.ErrOutOfRange) {
			t.Errorf("New(%d, Tishrei, 1): err = %v, want ErrOutOfRange", year, err)
		}
		if _, err := hdate.ToRD(year, hdate.Tishrei, 1); !errors.Is(err, hdate.ErrOutOfRange) {
			t.Errorf("ToRD(%d, Tishrei, 1): err = %v, want ErrOutOfRange", year, err)
		}
	}
	// Days that run off either end of the range.
	for _, tc := range []struct {
		year  int
		month hdate.HMonth
		day   int
	}{
		{1, hdate.Tishrei, 0},
		{hdate.MaxYear, hdate.Elul, 30},
		{5785, hdate.Tishrei, math.MaxInt32},
		{5785, hdate.Tishrei, math.MinInt32},
		{5785, hdate.HMonth(math.MaxInt32), 1},
	} {
		if _, err := hdate.ToRD(tc.year, tc.month, tc.day); !errors.Is(err, hdate.ErrOutOfRange) {
			t.Errorf("ToRD(%d, %d, %d): err = %v, want ErrOutOfRange", tc.year, tc.month, tc.day, err)
		}
	}
	for _, rd := range []greg.RD{hdate.Epoch, hdate.Epoch - 1, 10594614, math.MinInt32, math.MaxInt32} {
		if _, err := hdate.FromRD(rd); !errors.Is(err, hdate.ErrOutOfRange) {
			t.Errorf("FromRD(%d): err = %v, want ErrOutOfRange", rd, err)
		}
	}
	// before 1 Tishrei 1, and past the years greg.ToRD accepts
	for _, tc := range []struct {
		year  int
		month time.Month
		day   int
	}{
		{-3761, time.October, 6},
		{29008, time.January, 1},
		{math.MaxInt32, time.January, 1},
	} {
		if _, err := hdate.FromGregorian(tc.year, tc.month, tc.day); !errors.Is(err, hdate.ErrOutOfRange) {
			t.Errorf("FromGregorian(%d, %v, %d): err = %v, want ErrOutOfRange", tc.year, tc.month, tc.day, err)
		}
		if _, err := hdate.FromTime(time.Date(tc.year, tc.month, tc.day, 0, 0, 0, 0, time.UTC)); !errors.Is(err, hdate.ErrOutOfRange) {
			t.Errorf("FromTime(%d-%v-%d): err = %v, want ErrOutOfRange", tc.year, tc.month, tc.day, err)
		}
	}
	if _, err := hdate.FromProlepticGregorian(29008, time.January, 1); !errors.Is(err, hdate.ErrOutOfRange) {
		t.Errorf("FromProlepticGregorian(29008, January, 1): err = %v, want ErrOutOfRange", err)
	}
	if _, err := hdate.FromGregorian(1752, time.September, 5); !errors.Is(err, hdate.ErrInvalidDate) {
		t.Errorf("FromGregorian(1752, September, 5): err = %v, want ErrInvalidDate", err)
	}
	// hdate's sentinels are greg's
	if !errors.Is(greg.ErrOutOfRange, hdate.ErrOutOfRange) || !errors.Is(greg.ErrInvalidDate, hdate.ErrInvalidDate) {
		t.Error("hdate and greg sentinels differ")
	}
}

func TestInvalidDate(t *testing.T) {
	for _, tc := range []struct {
		month hdate.HMonth
		day   int
		msg   string
	}{
		{hdate.Kislev, 31, "invalid Hebrew day 31"},
		{hdate.Elul, 30, "invalid Hebrew day 30"},
		{hdate.Tishrei, 0, "invalid Hebrew day 0"},
		{0, 1, "invalid Hebrew Month %!HMonth(0)"},
		{15, 1, "invalid Hebrew Month %!HMonth(15)"},
	} {
		_, err := hdate.New(5785, tc.month, tc.day)
		if !errors.Is(err, hdate.ErrInvalidDate) || err.Error() != tc.msg {
			t.Errorf("New(5785, %d, %d): err = %v, want %q matching ErrInvalidDate", tc.month, tc.day, err, tc.msg)
		}
	}
}

func TestMustPanics(t *testing.T) {
	for name, f := range map[string]func(){
		"MustNew":           func() { hdate.MustNew(hdate.MaxYear+1, hdate.Tishrei, 1) },
		"MustToRD":          func() { hdate.MustToRD(0, hdate.Tishrei, 1) },
		"MustFromRD":        func() { hdate.MustFromRD(hdate.Epoch) },
		"MustFromGregorian": func() { hdate.MustFromGregorian(29008, time.January, 1) },
		"Next":              func() { hdate.MustNew(hdate.MaxYear, hdate.Elul, 29).Next() },
		"Prev":              func() { hdate.MustNew(1, hdate.Tishrei, 1).Prev() },
		"After":             func() { hdate.MustNew(hdate.MaxYear, hdate.Elul, 29).After(time.Sunday) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s did not panic", name)
				}
			}()
			f()
		}()
	}
}

func TestUnmarshalJSONOutOfRange(t *testing.T) {
	var hd hdate.HDate
	err := json.Unmarshal([]byte(`{"hy":32768,"hm":"Tishrei","hd":1}`), &hd)
	if !errors.Is(err, hdate.ErrOutOfRange) {
		t.Errorf("Unmarshal year 32768: err = %v, want ErrOutOfRange", err)
	}
	if err := json.Unmarshal([]byte(`{"hy":32767,"hm":"Elul","hd":29}`), &hd); err != nil || hd.Abs() != 10594613 {
		t.Errorf("Unmarshal 29 Elul 32767 = %+v, %v", hd, err)
	}
}

func TestAnniversaryPastMaxYear(t *testing.T) {
	orig := hdate.MustNew(5780, hdate.Cheshvan, 30)
	if _, err := hdate.Yahrzeit(hdate.MaxYear+1, orig); !errors.Is(err, hdate.ErrOutOfRange) {
		t.Errorf("Yahrzeit(MaxYear+1): err = %v, want ErrOutOfRange", err)
	}
	if _, err := hdate.BirthdayOrAnniversary(hdate.MaxYear+1, orig); !errors.Is(err, hdate.ErrOutOfRange) {
		t.Errorf("BirthdayOrAnniversary(MaxYear+1): err = %v, want ErrOutOfRange", err)
	}
	if _, err := hdate.Yahrzeit(hdate.MaxYear, orig); err != nil {
		t.Errorf("Yahrzeit(MaxYear): %v", err)
	}
}

// A year before MinYear has no days, and no month in it does.
func TestBeforeMinYear(t *testing.T) {
	for _, year := range []int{hdate.MinYear - 1, -1, -5000} {
		if n := hdate.DaysInYear(year); n != 0 {
			t.Errorf("DaysInYear(%d) = %d, want 0", year, n)
		}
		if n := hdate.DaysInMonth(hdate.Tishrei, year); n != 0 {
			t.Errorf("DaysInMonth(Tishrei, %d) = %d, want 0", year, n)
		}
		if hdate.LongCheshvan(year) {
			t.Errorf("LongCheshvan(%d) = true", year)
		}
		if hdate.ShortKislev(year) {
			t.Errorf("ShortKislev(%d) = true", year)
		}
	}
}

// DaysInYear stays total past MaxYear.
func TestDaysInYearOutsideRange(t *testing.T) {
	for _, year := range []int{hdate.MaxYear, hdate.MaxYear + 1, 100000, 5_000_000} {
		switch n := hdate.DaysInYear(year); n {
		case 353, 354, 355, 383, 384, 385:
		default:
			t.Errorf("DaysInYear(%d) = %d", year, n)
		}
	}
}
