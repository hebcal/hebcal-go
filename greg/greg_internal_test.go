package greg

import (
	"math"
	"testing"
	"time"
)

// gregAdjustmentBeginRD is hardcoded so that the hot path does not have to
// recompute it. Prove it stays in sync with the value ToRD derives, and that
// the day after it is the first Gregorian day.
func TestGregAdjustmentBeginRD(t *testing.T) {
	got := MustToRD(gregAdjustmentBeginYear, gregAdjustmentBeginMonth, gregAdjustmentBeginDay)
	if got != gregAdjustmentBeginRD {
		t.Errorf("gregAdjustmentBeginRD = %d, ToRD(begin) = %d", gregAdjustmentBeginRD, got)
	}
	end := MustToRD(gregAdjustmentEndYear, gregAdjustmentEndMonth, gregAdjustmentEndDay)
	if end != gregAdjustmentBeginRD+1 {
		t.Errorf("ToRD(end) = %d, want %d", end, gregAdjustmentBeginRD+1)
	}
}

var (
	leapYears = []int{2024, 1900, 2000, 1752, 1700, 88, -1, -101}
	sinkBool  bool
)

func BenchmarkIsLeapYear(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sinkBool = isLeapYear(leapYears[i%len(leapYears)])
	}
}

func TestIsLeapYear(t *testing.T) {
	for _, tc := range []struct {
		year int
		want bool
	}{
		{2024, true}, {2023, false}, {1900, false}, {2000, true},
		{1700, true}, // Julian rule
		{-1, true},   // 1 BCE
		{-101, true}, // Julian, divisible by 4 once shifted
	} {
		if got := isLeapYear(tc.year); got != tc.want {
			t.Errorf("isLeapYear(%d) = %v, want %v", tc.year, got, tc.want)
		}
	}
}

// The previous implementations, which routed integer math through float64.
// The integer versions must agree with them exactly.
func floatMod(x, y int64) int64 {
	X := float64(x)
	Y := float64(y)
	return int64(X - Y*math.Floor(X/Y))
}

func floatQuotient(x, y int64) int64 {
	return int64(math.Floor(float64(x) / float64(y)))
}

func TestModQuotientMatchFloatImpl(t *testing.T) {
	// Every divisor the package actually uses, plus small ones for coverage.
	divisors := []int64{1, 2, 3, 4, 7, 12, 100, 365, 400, 1461, 36524, 36525, 146097, 146100}

	// Cover both signs, zero, and values well outside the supported date range.
	var dividends []int64
	for x := int64(-2000); x <= 2000; x++ {
		dividends = append(dividends, x)
	}
	dividends = append(dividends,
		-146100, -146097, -36525, -36524, -1461, -365,
		639796, 737553, -365086, 1_000_000, -1_000_000,
		3_652_425, -3_652_425,
	)

	for _, y := range divisors {
		for _, x := range dividends {
			if got, want := quotient(x, y), floatQuotient(x, y); got != want {
				t.Fatalf("quotient(%d, %d) = %d, float impl = %d", x, y, got, want)
			}
			if got, want := mod(x, y), floatMod(x, y); got != want {
				t.Fatalf("mod(%d, %d) = %d, float impl = %d", x, y, got, want)
			}
			// The defining identity of floor division.
			if q, m := quotient(x, y), mod(x, y); y*q+m != x {
				t.Fatalf("y*quotient(x,y)+mod(x,y) != x for x=%d y=%d (q=%d m=%d)", x, y, q, m)
			}
			// divmod must agree with the two of them computed separately.
			if q, m := divmod(x, y); q != quotient(x, y) || m != mod(x, y) {
				t.Fatalf("divmod(%d, %d) = (%d, %d), want (%d, %d)",
					x, y, q, m, quotient(x, y), mod(x, y))
			}
		}
	}
}

// FromRD and ToRD must be exact inverses across the full supported range,
// including the Julian period, the 1752 transition, and dates BCE.
func TestRoundTripExhaustive(t *testing.T) {
	// -1_000_000 .. 800_000 spans roughly 2700 BCE through 2190 CE.
	for rd := RD(-1_000_000); rd <= 800_000; rd++ {
		year, month, day := FromRD(rd)
		if year == 0 {
			t.Fatalf("FromRD(%d) returned year 0", rd)
		}
		if month < time.January || month > time.December {
			t.Fatalf("FromRD(%d) returned month %d", rd, month)
		}
		if day < 1 || day > DaysIn(month, year) {
			t.Fatalf("FromRD(%d) = %d-%v-%d, day out of range (month has %d days)",
				rd, year, month, day, DaysIn(month, year))
		}
		if got, err := ToRD(year, month, day); err != nil || got != rd {
			t.Fatalf("round trip failed: FromRD(%d) = %d-%v-%d, ToRD(that) = %d, %v",
				rd, year, month, day, got, err)
		}
	}
}

// The proleptic conversions must likewise be exact inverses.
func TestProlepticRoundTripExhaustive(t *testing.T) {
	for rd := RD(-500_000); rd <= 800_000; rd++ {
		year, month, day := ProlepticFromRD(rd)
		if month < time.January || month > time.December {
			t.Fatalf("ProlepticFromRD(%d) returned month %d", rd, month)
		}
		if got, err := ProlepticToRD(year, month, day); err != nil || got != rd {
			t.Fatalf("proleptic round trip failed: ProlepticFromRD(%d) = %d-%v-%d, ProlepticToRD(that) = %d",
				rd, year, month, day, got)
		}
	}
}
