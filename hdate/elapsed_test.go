package hdate

import (
	"math"
	"testing"
	"time"

	"github.com/hebcal/hebcal-go/greg"

	"github.com/stretchr/testify/assert"
)

func TestElapsedDays(t *testing.T) {
	assert := assert.New(t)
	assert.Equal(greg.RD(2110760), elapsedDays(5780))
	assert.Equal(greg.RD(2084447), elapsedDays(5708))
	assert.Equal(greg.RD(1373677), elapsedDays(3762))
	assert.Equal(greg.RD(1340455), elapsedDays(3671))
	assert.Equal(greg.RD(450344), elapsedDays(1234))
	assert.Equal(greg.RD(44563), elapsedDays(123))
	assert.Equal(greg.RD(356), elapsedDays(2))
	assert.Equal(greg.RD(1), elapsedDays(1))
	assert.Equal(greg.RD(2104174), elapsedDays(5762))
	assert.Equal(greg.RD(2104528), elapsedDays(5763))
	assert.Equal(greg.RD(2104913), elapsedDays(5764))
	assert.Equal(greg.RD(2105268), elapsedDays(5765))
	assert.Equal(greg.RD(2105651), elapsedDays(5766))
}

// newYear, cached or not, is the R.D. of 1 Tishrei: Epoch plus the elapsed
// days. Run twice so that the second pass reads the cache.
func TestNewYearMatchesElapsedDays(t *testing.T) {
	for pass := 0; pass < 2; pass++ {
		for _, year := range []int{1, 2, 3761, edCacheMin - 1, edCacheMin, 5785, edCacheMax, edCacheMax + 1, MaxYear, MaxYear + 1} {
			if got, want := newYear(year), Epoch+elapsedDays(year); got != want {
				t.Fatalf("newYear(%d) = %d, want %d", year, got, want)
			}
		}
	}
}

// maxRD is hardcoded; it must be the day before 1 Tishrei of MaxYear+1, and
// 12/31 of greg.MaxYear must fall in MaxYear.
func TestMaxRD(t *testing.T) {
	if want := newYear(MaxYear+1) - 1; maxRD != want {
		t.Errorf("maxRD = %d, want %d", maxRD, want)
	}
	last := greg.MustToRD(greg.MaxYear, time.December, 31)
	if newYear(MaxYear) > last || newYear(MaxYear+1) <= last {
		t.Errorf("R.D. %d (12/31/%d) is not in Hebrew year %d", last, greg.MaxYear, MaxYear)
	}
}

// elapsedDaysRef is the elapsedDays this package used before yearstart.go:
// the classic computation, from the original C hebcal, in int64. It is the
// reference the new one is tested against.
func elapsedDaysRef(year int64) int64 {
	prevYear := year - 1
	mElapsed := 235*(prevYear/19) + // Months in complete 19 year lunar (Metonic) cycles so far
		12*(prevYear%19) + // Regular months in this cycle
		(((prevYear%19)*7 + 1) / 19) // Leap months this cycle

	pElapsed := 204 + 793*(mElapsed%1080)

	hElapsed := 5 +
		12*mElapsed +
		793*(mElapsed/1080) +
		(pElapsed / 1080)

	parts := (pElapsed % 1080) + 1080*(hElapsed%24)

	day := 1 + 29*mElapsed + (hElapsed / 24)

	altDay := day

	if (parts >= 19440) ||
		(((day % 7) == 2) && (parts >= 9924) && !IsLeapYear(int(year))) ||
		(((day % 7) == 1) && (parts >= 16789) && IsLeapYear(int(prevYear))) {
		altDay = day + 1
	}

	if altDay%7 == 0 || altDay%7 == 3 || altDay%7 == 5 {
		return altDay + 1
	}
	return altDay
}

// elapsedDays agrees with the reference on every year it serves.
func TestElapsedDaysMatchesRef(t *testing.T) {
	for year := MinYear; year <= cycleYears+1; year++ {
		if got, want := int64(elapsedDays(year)), elapsedDaysRef(int64(year)); got != want {
			t.Fatalf("elapsedDays(%d) = %d, want %d", year, got, want)
		}
	}
}

// The calendar repeats every cycleYears years, cycleDays days, which is
// what lets DaysInYear reduce a year past MaxYear into the first cycle.
func TestCycle(t *testing.T) {
	for _, year := range []int64{1, 2, 3, 5785, MaxYear, cycleYears - 1, cycleYears} {
		for k := int64(1); k <= 1000; k *= 10 {
			if got, want := elapsedDaysRef(year+k*cycleYears), elapsedDaysRef(year)+k*cycleDays; got != want {
				t.Fatalf("elapsedDaysRef(%d + %d cycles) = %d, want %d", year, k, got, want)
			}
		}
	}
}

func TestDaysInYearPastMaxYear(t *testing.T) {
	const big = math.MaxInt >> 23 // 2^40 where int is 64 bits
	years := []int{MaxYear + 1, MaxYear + 2, cycleYears - 1, cycleYears, cycleYears + 1, cycleYears + 2,
		5785 + cycleYears, 5785 + 1000*cycleYears, big, big + 1}
	for _, year := range years {
		want := int(elapsedDaysRef(int64(year)+1) - elapsedDaysRef(int64(year)))
		if got := DaysInYear(year); got != want {
			t.Errorf("DaysInYear(%d) = %d, want %d", year, got, want)
		}
	}
	// Far past where the reference's int64 arithmetic overflows.
	if got, want := DaysInYear(math.MaxInt), DaysInYear((math.MaxInt-1)%cycleYears+1); got != want {
		t.Errorf("DaysInYear(MaxInt) = %d, want %d", got, want)
	}
}

// estimateYear is the year of the date or, in the first 59 days of a year,
// the year before: what fromRD relies on to use the estimated year's
// length as the year type.
func TestEstimateYear(t *testing.T) {
	year := MinYear
	for rd := Epoch + 1; rd <= maxRD; rd++ {
		if rd == newYear(year+1) {
			year++
		}
		est := estimateYear(rd)
		if est != year && (est != year-1 || rd-newYear(year) >= 59) {
			t.Fatalf("estimateYear(%d) = %d, in year %d, day %d", rd, est, year, rd-newYear(year))
		}
	}
}

// fromRD can estimate year 0 for a date early in year 1, and then uses the
// length of year 0 as a year type, so it must be one of the six: year 0 is
// a leap year of 383 days.
func TestElapsedDaysYearZero(t *testing.T) {
	if got := elapsedDays(0); got != -383 {
		t.Errorf("elapsedDays(0) = %d, want -383", got)
	}
	if got := estimateYear(Epoch + 1); got != 0 {
		t.Errorf("estimateYear(Epoch+1) = %d, want 0", got)
	}
}
