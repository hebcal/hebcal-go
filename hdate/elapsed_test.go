package hdate

import (
	"testing"
	"time"

	"github.com/hebcal/hebcal-go/greg"

	"github.com/stretchr/testify/assert"
)

func TestElapsedDays(t *testing.T) {
	assert := assert.New(t)
	assert.Equal(int64(2110760), elapsedDays(5780))
	assert.Equal(int64(2084447), elapsedDays(5708))
	assert.Equal(int64(1373677), elapsedDays(3762))
	assert.Equal(int64(1340455), elapsedDays(3671))
	assert.Equal(int64(450344), elapsedDays(1234))
	assert.Equal(int64(44563), elapsedDays(123))
	assert.Equal(int64(356), elapsedDays(2))
	assert.Equal(int64(1), elapsedDays(1))
	assert.Equal(int64(2104174), elapsedDays(5762))
	assert.Equal(int64(2104528), elapsedDays(5763))
	assert.Equal(int64(2104913), elapsedDays(5764))
	assert.Equal(int64(2105268), elapsedDays(5765))
	assert.Equal(int64(2105651), elapsedDays(5766))
}

// newYear, cached or not, is the R.D. of 1 Tishrei: Epoch plus the elapsed
// days. Run twice so that the second pass reads the cache.
func TestNewYearMatchesElapsedDays(t *testing.T) {
	for pass := 0; pass < 2; pass++ {
		for _, year := range []int{1, 2, 3761, edCacheMin - 1, edCacheMin, 5785, edCacheMax, edCacheMax + 1, MaxYear, MaxYear + 1} {
			if got, want := int64(newYear(year)), int64(Epoch)+elapsedDays(year); got != want {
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
